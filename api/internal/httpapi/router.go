// Package httpapi serves the JSON API described by openapi/openapi.yaml.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/apigen"
)

// Error messages shared with sandbox-bun-hono-react-router and sandbox-swift-axum.
const (
	msgMalformedJSON  = "Malformed JSON in request body"
	msgNotFound       = "Not Found"
	msgInternalServer = "Internal Server Error"
)

// NewHandler builds the HTTP handler for every route under /api.
func NewHandler() http.Handler {
	mux := http.NewServeMux()

	strict := apigen.NewStrictHandlerWithOptions(&Server{}, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.DebugContext(r.Context(), "invalid request body", "error", err)
			writeError(w, http.StatusBadRequest, msgMalformedJSON)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			writeError(w, http.StatusInternalServerError, msgInternalServer)
		},
	})
	apigen.HandlerWithOptions(strict, apigen.StdHTTPServerOptions{
		BaseURL:    "/api",
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			// Path parameters are plain strings, so this only fires for
			// malformed requests that never reach a handler.
			writeError(w, http.StatusBadRequest, err.Error())
		},
	})

	// Unknown API routes (and known paths with an unsupported method) get a
	// JSON 404 like the Hono backend, instead of ServeMux's plain-text reply.
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, msgNotFound)
	})

	return mux
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apigen.Error{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
