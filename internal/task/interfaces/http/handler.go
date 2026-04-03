package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/tasks", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listTasks)
		r.Post("/", h.createTask)
		r.Get("/{id}", h.getTask)
		r.Delete("/{id}", h.deleteTask)
		r.Post("/{id}/pause", h.pauseTask)
		r.Post("/{id}/resume", h.resumeTask)
		r.Post("/{id}/start", h.startTask)
		r.Post("/{id}/stop", h.stopTask)
		r.Get("/{id}/messages", h.listMessages)
	})
}

// ─── Request types ───

type createTaskRequest struct {
	AgentVersionID   string   `json:"agentVersionId"`
	Name             string   `json:"name"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
}

// ─── Response types ───

type taskResponse struct {
	ID               string   `json:"id"`
	UserID           string   `json:"userId"`
	AgentVersionID   string   `json:"agentVersionId"`
	Name             string   `json:"name"`
	Status           int8     `json:"status"`
	PodName          string   `json:"podName"`
	VolumeName       string   `json:"volumeName"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
	ExpiresAt        int64    `json:"expiresAt"`
	CreatedAt        int64    `json:"createdAt"`
	UpdatedAt        int64    `json:"updatedAt"`
}

type taskListItemResponse struct {
	ID             string `json:"id"`
	UserID         string `json:"userId"`
	AgentVersionID string `json:"agentVersionId"`
	Name           string `json:"name"`
	Status         int8   `json:"status"`
	ExpiresAt      int64  `json:"expiresAt"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
}

type messageResponse struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	Role      int8   `json:"role"`
	Content   string `json:"content"`
	Metadata  string `json:"metadata"`
	CreatedAt int64  `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	items, _, err := h.app.Queries.ListTasks.Handle(r.Context(), &application.QueryListTasks{
		UserID: userID,
		Limit:  limit,
		Cursor: cursor,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]taskListItemResponse, len(items))
	for i, item := range items {
		resp[i] = toTaskListItemResponse(item)
	}

	var paginationCursor string
	hasMore := false
	if len(items) > 0 {
		paginationCursor = items[len(items)-1].ID
		hasMore = len(items) == limit
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		Cursor:  paginationCursor,
		HasMore: hasMore,
	})
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateTask.Handle(r.Context(), &application.CommandCreateTask{
		UserID:           userID,
		AgentVersionID:   req.AgentVersionID,
		Name:             req.Name,
		PluginVersionIDs: req.PluginVersionIDs,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toTaskResponse(dto))
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetTask.Handle(r.Context(), id, userID)
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toTaskResponse(dto))
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.DeleteTask.Handle(r.Context(), &application.CommandDeleteTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) pauseTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.PauseTask.Handle(r.Context(), &application.CommandPauseTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) resumeTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.ResumeTask.Handle(r.Context(), &application.CommandResumeTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stopTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.StopTask.Handle(r.Context(), &application.CommandStopTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) startTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.StartTask.Handle(r.Context(), &application.CommandStartTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dtos, err := h.app.Queries.ListMessages.Handle(r.Context(), id, userID)
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	resp := make([]messageResponse, len(dtos))
	for i, dto := range dtos {
		resp[i] = toMessageResponse(dto)
	}

	httpsrv.JSON(w, r, http.StatusOK, resp)
}

// ─── Error mapping ───

func mapTaskError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "task not found")
	case errors.Is(err, domain.ErrEmptyName):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyAgentVersionID):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrInvalidStatusTransition):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrConcurrentModification):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

// ─── DTO conversion helpers ───

func toTaskResponse(dto *application.TaskDTO) taskResponse {
	return taskResponse{
		ID:               dto.ID,
		UserID:           dto.UserID,
		AgentVersionID:   dto.AgentVersionID,
		Name:             dto.Name,
		Status:           dto.Status,
		PodName:          dto.PodName,
		VolumeName:       dto.VolumeName,
		PluginVersionIDs: dto.PluginVersionIDs,
		ExpiresAt:        dto.ExpiresAt,
		CreatedAt:        dto.CreatedAt,
		UpdatedAt:        dto.UpdatedAt,
	}
}

func toTaskListItemResponse(dto *application.TaskListItemDTO) taskListItemResponse {
	return taskListItemResponse{
		ID:             dto.ID,
		UserID:         dto.UserID,
		AgentVersionID: dto.AgentVersionID,
		Name:           dto.Name,
		Status:         dto.Status,
		ExpiresAt:      dto.ExpiresAt,
		CreatedAt:      dto.CreatedAt,
		UpdatedAt:      dto.UpdatedAt,
	}
}

func toMessageResponse(dto *application.MessageDTO) messageResponse {
	return messageResponse{
		ID:        dto.ID,
		TaskID:    dto.TaskID,
		Role:      dto.Role,
		Content:   dto.Content,
		Metadata:  dto.Metadata,
		CreatedAt: dto.CreatedAt,
	}
}
