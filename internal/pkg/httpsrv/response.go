package httpsrv

import (
	"encoding/json"
	"net/http"
)

// Envelope is the unified response envelope per REST API standard.
type Envelope struct {
	Data       any         `json:"data,omitempty"`
	Error      *ErrorBody  `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Meta       *Meta       `json:"meta,omitempty"`
}

type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

type FieldError struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

type Pagination struct {
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"hasMore"`
	Total   int64  `json:"total,omitempty"`
}

type Meta struct {
	RequestID string `json:"requestId,omitempty"`
}

func JSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	env := Envelope{
		Data: data,
		Meta: &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, status, env)
}

func JSONList(w http.ResponseWriter, r *http.Request, data any, pagination *Pagination) {
	env := Envelope{
		Data:       data,
		Pagination: pagination,
		Meta:       &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, http.StatusOK, env)
}

func JSONError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	env := Envelope{
		Error: &ErrorBody{Code: code, Message: message},
		Meta:  &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, status, env)
}

func JSONValidationError(w http.ResponseWriter, r *http.Request, details []FieldError) {
	env := Envelope{
		Error: &ErrorBody{
			Code:    "VALIDATION_FAILED",
			Message: "One or more fields failed validation",
			Details: details,
		},
		Meta: &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, http.StatusUnprocessableEntity, env)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
