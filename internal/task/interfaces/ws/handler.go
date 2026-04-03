package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/runnerclient"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// connWriter serializes all WebSocket writes through a mutex.
// The gorilla/websocket library allows only one concurrent writer per connection.
type connWriter struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (cw *connWriter) writeMessage(msg wsOutgoing) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	cw.mu.Lock()
	defer cw.mu.Unlock()
	return cw.conn.WriteMessage(websocket.TextMessage, data)
}

// ─── WS message types ───

type wsIncoming struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Allowed   bool   `json:"allowed,omitempty"`
}

type wsOutgoing struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	Streaming bool   `json:"streaming,omitempty"`
	Tool      string `json:"tool,omitempty"`
	Input     string `json:"input,omitempty"`
	Output    string `json:"output,omitempty"`
	Status    string `json:"status,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Command   string `json:"command,omitempty"`
	Path      string `json:"path,omitempty"`
	Action    string `json:"action,omitempty"`
	Message   string `json:"message,omitempty"`
}

type Handler struct {
	app       *application.Application
	orch      application.Orchestrator
	bootstrap application.BootstrapFetcher
	msgRepo   domain.MessageRepository
	jwtSecret []byte
}

func NewHandler(
	app *application.Application,
	orch application.Orchestrator,
	bootstrap application.BootstrapFetcher,
	msgRepo domain.MessageRepository,
	cfg *config.Config,
) *Handler {
	return &Handler{
		app:       app,
		orch:      orch,
		bootstrap: bootstrap,
		msgRepo:   msgRepo,
		jwtSecret: []byte(cfg.Auth.JWTSecret),
	}
}

func (h *Handler) Register(r chi.Router) {
	r.Get("/api/v1/tasks/{id}/ws", h.ServeWS)
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	// Token is passed as a query parameter because the browser WebSocket API does not
	// support custom headers. This means the token will appear in server access logs
	// and browser history. Use short-lived tokens and HTTPS to mitigate the risk.
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return h.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "invalid claims", http.StatusUnauthorized)
		return
	}

	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		http.Error(w, "invalid subject", http.StatusUnauthorized)
		return
	}

	taskID := chi.URLParam(r, "id")

	taskDTO, err := h.app.Queries.GetTask.Handle(r.Context(), taskID, userID)
	if err != nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	if taskDTO.Status != int8(domain.StatusRunning) {
		http.Error(w, "task is not running", http.StatusConflict)
		return
	}

	runnerAddr, err := h.orch.GetRunnerAddr(r.Context(), taskDTO.PodName)
	if err != nil {
		slog.Error("get runner addr", slog.Any("error", err))
		http.Error(w, "runner not available", http.StatusServiceUnavailable)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("ws upgrade", slog.Any("error", err))
		return
	}
	defer conn.Close()

	cw := &connWriter{conn: conn}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	client, err := runnerclient.Dial(ctx, runnerAddr)
	if err != nil {
		slog.Error("dial runner", slog.Any("error", err))
		cw.writeMessage(wsOutgoing{Type: "task_status", Status: "error", Message: "Failed to connect to runner"})
		return
	}
	defer client.Close()

	stream, err := client.Session(ctx)
	if err != nil {
		slog.Error("open session", slog.Any("error", err))
		cw.writeMessage(wsOutgoing{Type: "task_status", Status: "error", Message: "Failed to open session"})
		return
	}

	data, err := h.bootstrap.FetchBootstrapData(ctx, userID, taskDTO.AgentVersionID, taskDTO.PluginVersionIDs)
	if err != nil {
		slog.Error("fetch bootstrap", slog.Any("error", err))
		cw.writeMessage(wsOutgoing{Type: "task_status", Status: "error", Message: "Failed to load session data"})
		return
	}

	messages, err := h.app.Queries.ListMessages.Handle(ctx, taskID, userID)
	if err != nil {
		slog.Error("load messages", slog.Any("error", err))
	}

	history := make([]*pb.ConversationMessage, len(messages))
	for i, m := range messages {
		role := "user"
		switch domain.Role(m.Role) {
		case domain.RoleAssistant:
			role = "assistant"
		case domain.RoleSystem:
			role = "system"
		}
		history[i] = &pb.ConversationMessage{Role: role, Content: m.Content}
	}

	plugins := make([]*pb.PluginFile, len(data.Plugins))
	for i, p := range data.Plugins {
		plugins[i] = &pb.PluginFile{Name: p.Name, Type: p.Type, Content: p.Content}
	}

	if err := stream.Send(&pb.SessionRequest{
		Payload: &pb.SessionRequest_Start{
			Start: &pb.StartSession{
				TaskId:              taskID,
				SystemPrompt:        data.SystemPrompt,
				ConversationHistory: history,
				Plugins:             plugins,
			},
		},
	}); err != nil {
		slog.Error("send start", slog.Any("error", err))
		cw.writeMessage(wsOutgoing{Type: "task_status", Status: "error", Message: "Failed to start session"})
		return
	}

	// gRPC → WebSocket
	go func() {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				cw.writeMessage(wsOutgoing{Type: "task_status", Status: "ended"})
				cancel()
				return
			}
			if err != nil {
				slog.Error("recv from runner", slog.Any("error", err))
				cancel()
				return
			}

			out := grpcResponseToWS(resp)
			if out != nil {
				if out.Type == "assistant_text" && !out.Streaming {
					h.persistMessage(ctx, taskID, domain.RoleAssistant, out.Content)
				}
				cw.writeMessage(*out)
			}
		}
	}()

	// WebSocket → gRPC
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				slog.Info("ws closed normally")
			} else {
				slog.Error("ws read", slog.Any("error", err))
			}
			cancel()
			return
		}

		var incoming wsIncoming
		if err := json.Unmarshal(msgBytes, &incoming); err != nil {
			slog.Warn("ws unmarshal", slog.Any("error", err))
			continue
		}

		req := wsToGRPCRequest(&incoming)
		if req != nil {
			if incoming.Type == "message" {
				h.persistMessage(ctx, taskID, domain.RoleUser, incoming.Content)
			}
			if err := stream.Send(req); err != nil {
				slog.Error("send to runner", slog.Any("error", err))
				cancel()
				return
			}
		}
	}
}

func (h *Handler) persistMessage(ctx context.Context, taskID string, role domain.Role, content string) {
	msg, err := domain.NewMessage(taskID, role, content, "")
	if err != nil {
		return
	}
	if err := h.msgRepo.Save(ctx, msg); err != nil {
		slog.Error("persist message", slog.Any("error", err))
	}
}

func grpcResponseToWS(resp *pb.SessionResponse) *wsOutgoing {
	switch p := resp.Payload.(type) {
	case *pb.SessionResponse_AssistantText:
		return &wsOutgoing{Type: "assistant_text", Content: p.AssistantText.Content, Streaming: p.AssistantText.Streaming}
	case *pb.SessionResponse_ToolUse:
		return &wsOutgoing{Type: "tool_use", Tool: p.ToolUse.Tool, Input: p.ToolUse.Input, Status: p.ToolUse.Status}
	case *pb.SessionResponse_ToolResult:
		return &wsOutgoing{Type: "tool_result", Tool: p.ToolResult.Tool, Output: p.ToolResult.Output, Status: p.ToolResult.Status}
	case *pb.SessionResponse_PermissionRequest:
		return &wsOutgoing{Type: "permission_request", RequestID: p.PermissionRequest.RequestId, Tool: p.PermissionRequest.Tool, Command: p.PermissionRequest.Command}
	case *pb.SessionResponse_FileChanged:
		return &wsOutgoing{Type: "file_changed", Path: p.FileChanged.Path, Action: p.FileChanged.Action}
	case *pb.SessionResponse_SessionStatus:
		return &wsOutgoing{Type: "task_status", Status: p.SessionStatus.Status, Message: p.SessionStatus.Message}
	default:
		return nil
	}
}

func wsToGRPCRequest(msg *wsIncoming) *pb.SessionRequest {
	switch msg.Type {
	case "message":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_UserMessage{
				UserMessage: &pb.UserMessage{Content: msg.Content},
			},
		}
	case "permission_response":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_PermissionResponse{
				PermissionResponse: &pb.PermissionResponse{
					RequestId: msg.RequestID,
					Allowed:   msg.Allowed,
				},
			},
		}
	case "interrupt":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_Interrupt{
				Interrupt: &pb.Interrupt{},
			},
		}
	default:
		return nil
	}
}

func sendWSMessage(conn *websocket.Conn, msg wsOutgoing) {
	data, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, data)
}

func sendWSError(conn *websocket.Conn, message string) {
	sendWSMessage(conn, wsOutgoing{Type: "task_status", Status: "error", Message: message})
}
