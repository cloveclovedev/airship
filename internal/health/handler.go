// Package health answers the health checks of the backend process.
package health

import (
	"net/http"
	"sync/atomic"
)

// Handler serves the health check endpoints.
type Handler struct {
	ready atomic.Bool
}

// NewHandler returns a Handler that is not ready yet.
func NewHandler() *Handler {
	return &Handler{}
}

// Register adds the health check routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /livez", h.livez)
	mux.HandleFunc("GET /readyz", h.readyz)
}

// SetReady marks the backend ready, so that /readyz succeeds from now on.
func (h *Handler) SetReady() {
	h.ready.Store(true)
}

// livez succeeds while the process runs.
func (h *Handler) livez(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// readyz succeeds only after SetReady.
func (h *Handler) readyz(w http.ResponseWriter, _ *http.Request) {
	if !h.ready.Load() {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}
