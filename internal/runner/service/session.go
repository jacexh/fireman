package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/runner/ccevent"
	"github.com/jacexh/fireman/internal/runner/process"
)

type RunnerService struct {
	pb.UnimplementedRunnerServiceServer
	ccBinary   string
	workDir    string
	pluginsDir string
}

func NewRunnerService(ccBinary, workDir, pluginsDir string) *RunnerService {
	return &RunnerService{
		ccBinary:   ccBinary,
		workDir:    workDir,
		pluginsDir: pluginsDir,
	}
}

func (s *RunnerService) Session(stream pb.RunnerService_SessionServer) error {
	req, err := stream.Recv()
	if err != nil {
		return fmt.Errorf("recv start: %w", err)
	}
	start := req.GetStart()
	if start == nil {
		return fmt.Errorf("first message must be StartSession")
	}

	slog.Info("session starting", slog.String("task_id", start.TaskId))

	if err := s.writePlugins(start.Plugins); err != nil {
		sendStatus(stream, "error", fmt.Sprintf("plugin write failed: %v", err))
		return err
	}

	args := []string{"--json", "--plugins-dir", s.pluginsDir}
	if start.SystemPrompt != "" {
		args = append(args, "--system-prompt", start.SystemPrompt)
	}

	mgr := process.NewManager(s.ccBinary, s.workDir, s.pluginsDir)
	if err := mgr.Start(stream.Context(), args); err != nil {
		sendStatus(stream, "error", fmt.Sprintf("cc start failed: %v", err))
		return err
	}
	defer mgr.Stop()

	for _, msg := range start.ConversationHistory {
		data, _ := json.Marshal(map[string]string{"role": msg.Role, "content": msg.Content})
		data = append(data, '\n')
		if err := mgr.WriteStdin(data); err != nil {
			slog.Error("write history failed", slog.Any("error", err))
			break
		}
	}

	sendStatus(stream, "ready", "")

	go func() {
		for line := range mgr.Lines() {
			var ev ccevent.Event
			if err := json.Unmarshal(line, &ev); err != nil {
				slog.Warn("unmarshal cc event", slog.Any("error", err), slog.String("line", string(line)))
				continue
			}
			resp := eventToResponse(&ev)
			if resp != nil {
				if err := stream.Send(resp); err != nil {
					slog.Error("send response", slog.Any("error", err))
					return
				}
			}
		}
		sendStatus(stream, "ended", "")
	}()

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		switch p := req.Payload.(type) {
		case *pb.SessionRequest_UserMessage:
			data := []byte(p.UserMessage.Content + "\n")
			if err := mgr.WriteStdin(data); err != nil {
				slog.Error("write user message", slog.Any("error", err))
			}
		case *pb.SessionRequest_PermissionResponse:
			data, _ := json.Marshal(map[string]any{
				"type":       "permission_response",
				"request_id": p.PermissionResponse.RequestId,
				"allowed":    p.PermissionResponse.Allowed,
			})
			data = append(data, '\n')
			if err := mgr.WriteStdin(data); err != nil {
				slog.Error("write permission response", slog.Any("error", err))
			}
		case *pb.SessionRequest_Interrupt:
			if err := mgr.Interrupt(); err != nil {
				slog.Error("interrupt cc", slog.Any("error", err))
			}
		}
	}
}

func (s *RunnerService) writePlugins(plugins []*pb.PluginFile) error {
	typeDir := map[string]string{
		"skill":   "skills",
		"hook":    "hooks",
		"command": "commands",
		"rule":    "rules",
	}

	for _, pf := range plugins {
		dir, ok := typeDir[pf.Type]
		if !ok {
			dir = pf.Type
		}
		dirPath := filepath.Join(s.pluginsDir, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return err
		}
		filePath := filepath.Join(dirPath, pf.Name+".md")
		if err := os.WriteFile(filePath, []byte(pf.Content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func eventToResponse(ev *ccevent.Event) *pb.SessionResponse {
	switch ev.Type {
	case ccevent.TypeAssistant:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_AssistantText{
				AssistantText: &pb.AssistantText{Content: ev.Text, Streaming: ev.Streaming},
			},
		}
	case ccevent.TypeToolUse:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_ToolUse{
				ToolUse: &pb.ToolUse{Tool: ev.Tool, Input: ev.Input, Status: ev.Status},
			},
		}
	case ccevent.TypeToolResult:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_ToolResult{
				ToolResult: &pb.ToolResult{Tool: ev.Tool, Output: ev.Output, Status: ev.Status},
			},
		}
	case ccevent.TypePermissionRequest:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_PermissionRequest{
				PermissionRequest: &pb.PermissionRequest{RequestId: ev.RequestID, Tool: ev.Tool, Command: ev.Command},
			},
		}
	case ccevent.TypeFileChanged:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_FileChanged{
				FileChanged: &pb.FileChanged{Path: ev.Path, Action: ev.Action},
			},
		}
	default:
		return nil
	}
}

func sendStatus(stream pb.RunnerService_SessionServer, status, message string) {
	stream.Send(&pb.SessionResponse{ //nolint:errcheck
		Payload: &pb.SessionResponse_SessionStatus{
			SessionStatus: &pb.SessionStatus{Status: status, Message: message},
		},
	})
}
