package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
	cfg *config.Config
}

func NewHandler(app *application.Application, cfg *config.Config) *Handler {
	return &Handler{app: app, cfg: cfg}
}

func (h *Handler) Register(r chi.Router) {
	r.Route("/api/v1/env-vars", func(r chi.Router) {
		r.Use(httpsrv.AuthRequired(&h.cfg.Auth))
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Put("/{id}", h.update)
		r.Delete("/{id}", h.delete)
	})
}

type createRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Scope int    `json:"scope"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.Create.Handle(r.Context(), &application.CommandCreateEnvVar{
		UserID: userID,
		Key:    req.Key,
		Value:  req.Value,
		Scope:  req.Scope,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, dto)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())
	dtos, err := h.app.Queries.List.Handle(r.Context(), &application.QueryListEnvVars{
		UserID: userID,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, dtos)
}

type updateRequest struct {
	Value string `json:"value"`
	Scope int    `json:"scope"`
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.Update.Handle(r.Context(), &application.CommandUpdateEnvVar{
		UserID: userID,
		ID:     id,
		Value:  req.Value,
		Scope:  req.Scope,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.Delete.Handle(r.Context(), &application.CommandDeleteEnvVar{
		UserID: userID,
		ID:     id,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func mapEnvVarError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, application.ErrKeyAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrEnvVarNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, application.ErrForbidden):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, domain.ErrEmptyKey):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyValue):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrInvalidScope):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
