// Package httpapi serves the JSON API described by openapi/openapi.yaml.
package httpapi

import (
	"net/http"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/apigen"
)

// NewHandler builds the HTTP handler for every route under /api.
func NewHandler(tasks TaskStore) http.Handler {
	mux := http.NewServeMux()

	apigen.HandlerWithOptions(&Server{tasks: tasks}, apigen.StdHTTPServerOptions{
		BaseURL:    "/api",
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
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

	return chain(mux, logRequests, recoverPanics, securityHeaders, limitBody)
}
