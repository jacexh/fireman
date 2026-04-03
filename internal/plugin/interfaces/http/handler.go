package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/plugins", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listPlugins)
		r.Post("/", h.createPlugin)
		r.Get("/{id}", h.getPlugin)
		r.Put("/{id}", h.updatePlugin)
		r.Delete("/{id}", h.deletePlugin)
		r.Post("/{id}/versions", h.createPluginVersion)
		r.Get("/{id}/versions", h.listPluginVersions)
		r.Put("/{id}/visibility", h.updateVisibility)
	})
}

// ─── Request types ───

type createPluginRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Type        domain.PluginType `json:"type"`
}

type updatePluginRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createPluginVersionRequest struct {
	Content string `json:"content"`
}

type updateVisibilityRequest struct {
	Visibility domain.Visibility `json:"visibility"`
}

// ─── Response types ───

type pluginResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        int8   `json:"type"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type pluginListItemResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        int8   `json:"type"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type pluginVersionResponse struct {
	ID            string `json:"id"`
	PluginID      string `json:"pluginId"`
	VersionNumber int    `json:"versionNumber"`
	Content       string `json:"content"`
	CreatedAt     int64  `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listPlugins(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	items, _, err := h.app.Queries.ListPlugins.Handle(r.Context(), &application.QueryListPlugins{
		UserID: userID,
		Limit:  limit,
		Cursor: cursor,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]pluginListItemResponse, len(items))
	for i, item := range items {
		resp[i] = toPluginListItemResponse(item)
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

func (h *Handler) createPlugin(w http.ResponseWriter, r *http.Request) {
	var req createPluginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreatePlugin.Handle(r.Context(), &application.CommandCreatePlugin{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
	})
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toPluginResponse(dto))
}

func (h *Handler) getPlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetPlugin.Handle(r.Context(), id, userID)
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toPluginResponse(dto))
}

func (h *Handler) updatePlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updatePluginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.UpdatePlugin.Handle(r.Context(), &application.CommandUpdatePlugin{
		ID:          id,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deletePlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.DeletePlugin.Handle(r.Context(), &application.CommandDeletePlugin{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createPluginVersion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req createPluginVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreatePluginVersion.Handle(r.Context(), &application.CommandCreatePluginVersion{
		PluginID: id,
		UserID:   userID,
		Content:  req.Content,
	})
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toPluginVersionResponse(dto))
}

func (h *Handler) listPluginVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dtos, err := h.app.Queries.ListPluginVersions.Handle(r.Context(), id, userID)
	if err != nil {
		mapPluginError(w, r, err)
		return
	}

	resp := make([]pluginVersionResponse, len(dtos))
	for i, dto := range dtos {
		resp[i] = toPluginVersionResponse(dto)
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
		mapPluginError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Error mapping ───

func mapPluginError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrPluginNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "plugin not found")
	case errors.Is(err, domain.ErrEmptyName):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyContent):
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

func toPluginResponse(dto *application.PluginDTO) pluginResponse {
	return pluginResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Type:        int8(dto.Type),
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toPluginListItemResponse(dto *application.PluginListItemDTO) pluginListItemResponse {
	return pluginListItemResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Type:        int8(dto.Type),
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toPluginVersionResponse(dto *application.PluginVersionDTO) pluginVersionResponse {
	return pluginVersionResponse{
		ID:            dto.ID,
		PluginID:      dto.PluginID,
		VersionNumber: dto.VersionNumber,
		Content:       dto.Content,
		CreatedAt:     dto.CreatedAt,
	}
}
