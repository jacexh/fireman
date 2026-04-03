package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/agents", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listAgents)
		r.Post("/", h.createAgent)
		r.Get("/{id}", h.getAgent)
		r.Put("/{id}", h.updateAgent)
		r.Delete("/{id}", h.deleteAgent)
		r.Post("/{id}/versions", h.createAgentVersion)
		r.Get("/{id}/versions", h.listAgentVersions)
		r.Put("/{id}/visibility", h.updateVisibility)
	})
}

// ─── Request types ───

type createAgentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type updateAgentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type createAgentVersionRequest struct {
	SystemPrompt     string   `json:"systemPrompt"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
}

type updateVisibilityRequest struct {
	Visibility domain.Visibility `json:"visibility"`
}

// ─── Response types ───

type agentResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type agentListItemResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type agentVersionResponse struct {
	ID               string   `json:"id"`
	AgentID          string   `json:"agentId"`
	VersionNumber    int      `json:"versionNumber"`
	SystemPrompt     string   `json:"systemPrompt"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
	CreatedAt        int64    `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listAgents(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	items, _, err := h.app.Queries.ListAgents.Handle(r.Context(), &application.QueryListAgents{
		UserID: userID,
		Limit:  limit,
		Cursor: cursor,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]agentListItemResponse, len(items))
	for i, item := range items {
		resp[i] = toAgentListItemResponse(item)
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

func (h *Handler) createAgent(w http.ResponseWriter, r *http.Request) {
	var req createAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateAgent.Handle(r.Context(), &application.CommandCreateAgent{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toAgentResponse(dto))
}

func (h *Handler) getAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetAgent.Handle(r.Context(), id, userID)
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toAgentResponse(dto))
}

func (h *Handler) updateAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.UpdateAgent.Handle(r.Context(), &application.CommandUpdateAgent{
		ID:          id,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deleteAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.DeleteAgent.Handle(r.Context(), &application.CommandDeleteAgent{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createAgentVersion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req createAgentVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateAgentVersion.Handle(r.Context(), &application.CommandCreateAgentVersion{
		AgentID:          id,
		UserID:           userID,
		SystemPrompt:     req.SystemPrompt,
		PluginVersionIDs: req.PluginVersionIDs,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toAgentVersionResponse(dto))
}

func (h *Handler) listAgentVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dtos, err := h.app.Queries.ListAgentVersions.Handle(r.Context(), id, userID)
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	resp := make([]agentVersionResponse, len(dtos))
	for i, dto := range dtos {
		resp[i] = toAgentVersionResponse(dto)
	}

	httpsrv.JSON(w, r, http.StatusOK, resp)
}

func (h *Handler) updateVisibility(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.UpdateVisibility.Handle(r.Context(), &application.CommandUpdateVisibility{
		ID:         id,
		UserID:     userID,
		Visibility: req.Visibility,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Error mapping ───

func mapAgentError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrAgentNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "agent not found")
	case errors.Is(err, domain.ErrEmptyName):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptySystemPrompt):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrNameAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrConcurrentModification):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

// ─── DTO conversion helpers ───

func toAgentResponse(dto *application.AgentDTO) agentResponse {
	return agentResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Icon:        dto.Icon,
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toAgentListItemResponse(dto *application.AgentListItemDTO) agentListItemResponse {
	return agentListItemResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Icon:        dto.Icon,
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toAgentVersionResponse(dto *application.AgentVersionDTO) agentVersionResponse {
	return agentVersionResponse{
		ID:               dto.ID,
		AgentID:          dto.AgentID,
		VersionNumber:    dto.VersionNumber,
		SystemPrompt:     dto.SystemPrompt,
		PluginVersionIDs: dto.PluginVersionIDs,
		CreatedAt:        dto.CreatedAt,
	}
}
