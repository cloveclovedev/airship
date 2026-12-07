// Package kiosk serves the clock page for a kiosk browser.
package kiosk

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

// content holds the template of the page and the static files that the page names.
//
//go:embed templates static
var content embed.FS

// pageTemplate is the template of the clock page.
var pageTemplate = template.Must(template.ParseFS(content, "templates/clock.html"))

// Handler serves the clock page and its static files.
type Handler struct {
	files http.Handler
	// etags holds the ETag of each static file, by its path under static/.
	etags map[string]string
}

// NewHandler returns a Handler that serves the embedded files.
func NewHandler() *Handler {
	static, err := fs.Sub(content, "static")
	if err != nil {
		// fs.Sub fails only for an invalid path name, and "static" is valid.
		panic(err)
	}
	etags, err := hashFiles(static)
	if err != nil {
		// The files are embedded, so reading them fails only for a bug.
		panic(err)
	}
	return &Handler{
		files: http.StripPrefix("/static/", http.FileServerFS(static)),
		etags: etags,
	}
}

// hashFiles returns an ETag for each file in fsys: a hash of its content.
func hashFiles(fsys fs.FS) (map[string]string, error) {
	etags := make(map[string]string)
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		etags[path] = `"` + hex.EncodeToString(sum[:16]) + `"`
		return nil
	})
	return etags, err
}

// Register adds the routes of the clock page to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.page)
	mux.HandleFunc("GET /static/", h.static)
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

// static serves one embedded file. It answers 404 for a directory, so that
// it lists no files. Embedded files have no modification time, so each file
// gets an ETag from its content: the browser keeps the file and asks again
// with If-None-Match, and a deploy that changes the file changes the ETag.
func (h *Handler) static(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/static/")
	etag, ok := h.etags[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	h.files.ServeHTTP(w, r)
}
