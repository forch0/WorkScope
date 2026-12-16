// Package httpx provides the HTTP plumbing shared by all API modules:
// JSON responses, the consistent error envelope, and middleware.
package httpx

import (
	"encoding/json"
	"net/http"
)

// ErrorEnvelope is the single error shape every endpoint returns
// (spec §10.5: consistent errors).
type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorEnvelope{Error: ErrorBody{Code: code, Message: message}})
}

func NotImplemented(w http.ResponseWriter) {
	Error(w, http.StatusNotImplemented, "not_implemented", "endpoint not yet implemented")
}
