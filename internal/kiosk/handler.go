// Package kiosk serves the clock page for a kiosk browser.
package kiosk

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

// content holds the template of the page and the static files that the page names.
//
//go:embed templates static
var content embed.FS

// pageTemplate is the template of the clock page.
var pageTemplate = template.Must(template.ParseFS(content, "templates/clock.html"))

// Handler serves the clock page and its static files.
type Handler struct {
	static http.Handler
}

// NewHandler returns a Handler that serves the embedded files.
func NewHandler() *Handler {
	static, err := fs.Sub(content, "static")
	if err != nil {
		// fs.Sub fails only for an invalid path name, and "static" is valid.
		panic(err)
	}
	return &Handler{
		static: http.StripPrefix("/static/", http.FileServerFS(static)),
	}
}

// Register adds the routes of the clock page to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.page)
	mux.Handle("GET /static/", h.static)
}

// page renders the clock page.
func (h *Handler) page(w http.ResponseWriter, _ *http.Request) {
	// Render to a buffer first, so that a failed render answers 500 and
	// sends no part of the page.
	var buf bytes.Buffer
	if err := pageTemplate.Execute(&buf, nil); err != nil {
		log.Printf("render the clock page: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}
