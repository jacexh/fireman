package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/user/application"
	"github.com/jacexh/fireman/internal/user/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router) {
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", h.register)
		r.Post("/login", h.login)
	})
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	var fieldErrors []httpsrv.FieldError
	if req.Username == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "username", Issue: "Required"})
	}
	if req.Email == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "email", Issue: "Required"})
	}
	if req.Password == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "password", Issue: "Required"})
	}
	if len(fieldErrors) > 0 {
		httpsrv.JSONValidationError(w, r, fieldErrors)
		return
	}

	dto, err := h.app.Commands.Register.Handle(r.Context(), &application.CommandRegisterUser{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		mapUserError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, dto)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Email and password are required")
		return
	}

	dto, err := h.app.Commands.Login.Handle(r.Context(), &application.CommandLogin{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		mapUserError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, dto)
}

func mapUserError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, application.ErrEmailAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrUsernameAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrInvalidCredentials):
		httpsrv.JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	case errors.Is(err, domain.ErrInvalidEmail):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrWeakPassword):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyUsername):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
