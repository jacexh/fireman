package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/marketplace", func(r chi.Router) {
		r.Use(auth)
		r.Get("/plugins", h.listPlugins)
		r.Get("/plugins/{id}", h.getPlugin)
		r.Post("/plugins/{id}/install", h.installPlugin)
		r.Delete("/plugins/{id}/install", h.uninstallPlugin)
		r.Get("/agents", h.listAgents)
		r.Get("/agents/{id}", h.getAgent)
		r.Post("/agents/{id}/install", h.installAgent)
		r.Delete("/agents/{id}/install", h.uninstallAgent)
	})
}

// ─── Request types ───

type installPluginRequest struct {
	VersionID string `json:"versionId"`
}

type installAgentRequest struct {
	VersionID string `json:"versionId"`
}

// ─── Response types ───

type marketplacePluginResponse struct {
	ID           string `json:"id"`
	AuthorID     string `json:"authorId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Type         int8   `json:"type"`
	InstallCount int64  `json:"installCount"`
	Installed    bool   `json:"installed"`
	PublishedAt  int64  `json:"publishedAt"`
	CreatedAt    int64  `json:"createdAt"`
}

type pluginVersionSummaryResponse struct {
	ID            string `json:"id"`
	VersionNumber int    `json:"versionNumber"`
	CreatedAt     int64  `json:"createdAt"`
}

type marketplacePluginDetailResponse struct {
	ID                 string                         `json:"id"`
	AuthorID           string                         `json:"authorId"`
	Name               string                         `json:"name"`
	Description        string                         `json:"description"`
	Type               int8                           `json:"type"`
	InstallCount       int64                          `json:"installCount"`
	Installed          bool                           `json:"installed"`
	InstalledVersionID string                         `json:"installedVersionId,omitempty"`
	PublishedAt        int64                          `json:"publishedAt"`
	CreatedAt          int64                          `json:"createdAt"`
	Versions           []pluginVersionSummaryResponse `json:"versions"`
}

type marketplaceAgentResponse struct {
	ID           string `json:"id"`
	AuthorID     string `json:"authorId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Icon         string `json:"icon"`
	InstallCount int64  `json:"installCount"`
	Installed    bool   `json:"installed"`
	PublishedAt  int64  `json:"publishedAt"`
	CreatedAt    int64  `json:"createdAt"`
}

type agentVersionSummaryResponse struct {
	ID            string `json:"id"`
	VersionNumber int    `json:"versionNumber"`
	CreatedAt     int64  `json:"createdAt"`
}

type marketplaceAgentDetailResponse struct {
	ID                 string                        `json:"id"`
	AuthorID           string                        `json:"authorId"`
	Name               string                        `json:"name"`
	Description        string                        `json:"description"`
	Icon               string                        `json:"icon"`
	InstallCount       int64                         `json:"installCount"`
	Installed          bool                          `json:"installed"`
	InstalledVersionID string                        `json:"installedVersionId,omitempty"`
	PublishedAt        int64                         `json:"publishedAt"`
	CreatedAt          int64                         `json:"createdAt"`
	Versions           []agentVersionSummaryResponse `json:"versions"`
}

// ─── Handlers ───

func (h *Handler) listPlugins(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	search := r.URL.Query().Get("search")

	var pluginType *int8
	if typeStr := r.URL.Query().Get("type"); typeStr != "" {
		v, err := strconv.ParseInt(typeStr, 10, 8)
		if err == nil {
			t := int8(v)
			pluginType = &t
		}
	}

	items, total, err := h.app.Queries.ListMarketplacePlugins.Handle(r.Context(), &application.QueryListMarketplacePlugins{
		UserID: userID,
		Search: search,
		Type:   pluginType,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	resp := make([]marketplacePluginResponse, len(items))
	for i, item := range items {
		resp[i] = toMarketplacePluginResponse(item)
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		HasMore: int64(offset+limit) < total,
		Total:   total,
	})
}

func (h *Handler) getPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetMarketplacePlugin.Handle(r.Context(), pluginID, userID)
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toMarketplacePluginDetailResponse(dto))
}

func (h *Handler) installPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	var req installPluginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	if req.VersionID == "" {
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "versionId is required")
		return
	}

	err := h.app.Commands.InstallPlugin.Handle(r.Context(), &application.CommandInstallPlugin{
		UserID:          userID,
		PluginID:        pluginID,
		PluginVersionID: req.VersionID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uninstallPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.UninstallPlugin.Handle(r.Context(), &application.CommandUninstallPlugin{
		UserID:   userID,
		PluginID: pluginID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listAgents(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	search := r.URL.Query().Get("search")

	items, total, err := h.app.Queries.ListMarketplaceAgents.Handle(r.Context(), &application.QueryListMarketplaceAgents{
		UserID: userID,
		Search: search,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	resp := make([]marketplaceAgentResponse, len(items))
	for i, item := range items {
		resp[i] = toMarketplaceAgentResponse(item)
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		HasMore: int64(offset+limit) < total,
		Total:   total,
	})
}

func (h *Handler) getAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetMarketplaceAgent.Handle(r.Context(), agentID, userID)
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toMarketplaceAgentDetailResponse(dto))
}

func (h *Handler) installAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	var req installAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	if req.VersionID == "" {
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "versionId is required")
		return
	}

	err := h.app.Commands.InstallAgent.Handle(r.Context(), &application.CommandInstallAgent{
		UserID:         userID,
		AgentID:        agentID,
		AgentVersionID: req.VersionID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uninstallAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.UninstallAgent.Handle(r.Context(), &application.CommandUninstallAgent{
		UserID:  userID,
		AgentID: agentID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Error mapping ───

func mapMarketplaceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrResourceNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, domain.ErrResourceNotPublic):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, domain.ErrVersionNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "version not found")
	case errors.Is(err, domain.ErrInstallationNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "not installed")
	case errors.Is(err, domain.ErrSameVersion):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrEmptyVersionID):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

// ─── DTO conversion helpers ───

func toMarketplacePluginResponse(dto *application.MarketplacePluginDTO) marketplacePluginResponse {
	return marketplacePluginResponse{
		ID:           dto.ID,
		AuthorID:     dto.AuthorID,
		Name:         dto.Name,
		Description:  dto.Description,
		Type:         dto.Type,
		InstallCount: dto.InstallCount,
		Installed:    dto.Installed,
		PublishedAt:  dto.PublishedAt,
		CreatedAt:    dto.CreatedAt,
	}
}

func toMarketplacePluginDetailResponse(dto *application.MarketplacePluginDetailDTO) marketplacePluginDetailResponse {
	versions := make([]pluginVersionSummaryResponse, len(dto.Versions))
	for i, v := range dto.Versions {
		versions[i] = pluginVersionSummaryResponse{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     v.CreatedAt,
		}
	}
	return marketplacePluginDetailResponse{
		ID:                 dto.ID,
		AuthorID:           dto.AuthorID,
		Name:               dto.Name,
		Description:        dto.Description,
		Type:               dto.Type,
		InstallCount:       dto.InstallCount,
		Installed:          dto.Installed,
		InstalledVersionID: dto.InstalledVersionID,
		PublishedAt:        dto.PublishedAt,
		CreatedAt:          dto.CreatedAt,
		Versions:           versions,
	}
}

func toMarketplaceAgentResponse(dto *application.MarketplaceAgentDTO) marketplaceAgentResponse {
	return marketplaceAgentResponse{
		ID:           dto.ID,
		AuthorID:     dto.AuthorID,
		Name:         dto.Name,
		Description:  dto.Description,
		Icon:         dto.Icon,
		InstallCount: dto.InstallCount,
		Installed:    dto.Installed,
		PublishedAt:  dto.PublishedAt,
		CreatedAt:    dto.CreatedAt,
	}
}

func toMarketplaceAgentDetailResponse(dto *application.MarketplaceAgentDetailDTO) marketplaceAgentDetailResponse {
	versions := make([]agentVersionSummaryResponse, len(dto.Versions))
	for i, v := range dto.Versions {
		versions[i] = agentVersionSummaryResponse{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     v.CreatedAt,
		}
	}
	return marketplaceAgentDetailResponse{
		ID:                 dto.ID,
		AuthorID:           dto.AuthorID,
		Name:               dto.Name,
		Description:        dto.Description,
		Icon:               dto.Icon,
		InstallCount:       dto.InstallCount,
		Installed:          dto.Installed,
		InstalledVersionID: dto.InstalledVersionID,
		PublishedAt:        dto.PublishedAt,
		CreatedAt:          dto.CreatedAt,
		Versions:           versions,
	}
}
