package kiosk

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// get returns the response to a GET request for path on mux.
func get(mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// newMux returns a ServeMux with the routes of a new Handler.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	NewHandler().Register(mux)
	return mux
}

func TestPageReturnsTheClockPage(t *testing.T) {
	rec := get(newMux(), "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("GET / Content-Type = %q, want %q", got, "text/html; charset=utf-8")
	}
	body := rec.Body.String()
	for _, id := range []string{`id="clock-time"`, `id="clock-date"`, `id="connection-notice"`, `id="backend-time"`} {
		if !strings.Contains(body, id) {
			t.Errorf("GET / body has no element with %s", id)
		}
	}
}

// pageLink matches a file that the page names in href or src.
var pageLink = regexp.MustCompile(`(?:href|src)="([^"]+)"`)

// cssURL matches a file that a style sheet names in url().
var cssURL = regexp.MustCompile(`url\("([^"]+)"\)`)

func TestEachFileThatThePageNamesReturnsOK(t *testing.T) {
	mux := newMux()
	page := get(mux, "/").Body.String()

	var paths []string
	for _, m := range pageLink.FindAllStringSubmatch(page, -1) {
		paths = append(paths, m[1])
	}
	if len(paths) == 0 {
		t.Fatal("GET / names no file")
	}
	for i := 0; i < len(paths); i++ {
		path := paths[i]
		rec := get(mux, path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, rec.Code, http.StatusOK)
			continue
		}
		if strings.HasSuffix(path, ".css") {
			// A style sheet names its files relative to its own directory.
			dir := path[:strings.LastIndex(path, "/")+1]
			for _, m := range cssURL.FindAllStringSubmatch(rec.Body.String(), -1) {
				paths = append(paths, dir+m[1])
			}
		}
	}
	for _, want := range []string{"/static/clock.css", "/static/clock.js", "/static/connection.js", "/static/pointer.js", "/static/fonts/NotoSansJP-Regular.otf"} {
		found := false
		for _, p := range paths {
			found = found || p == want
		}
		if !found {
			t.Errorf("the page and its style sheets do not name %s", want)
		}
	}
}

// pointerRule matches a rule of a style sheet whose selectors name the class
// pointer-hidden and whose block holds cursor: none, with any white space.
var pointerRule = regexp.MustCompile(`\.pointer-hidden\b[^{}]*\{[^}]*cursor:\s*none;`)

func TestPageStartsWithThePointerHidden(t *testing.T) {
	mux := newMux()
	page := get(mux, "/").Body.String()

	if !strings.Contains(page, `<html lang="ja" class="pointer-hidden">`) {
		t.Error("GET / has no class pointer-hidden on <html>")
	}
	if !strings.Contains(page, `src="/static/pointer.js"`) {
		t.Error("GET / does not name /static/pointer.js")
	}
	css := get(mux, "/static/clock.css").Body.String()
	if !pointerRule.MatchString(css) {
		t.Error("clock.css has no rule cursor: none for the class pointer-hidden")
	}
}

func TestFontLicenseIsServedNextToTheFont(t *testing.T) {
	rec := get(newMux(), "/static/fonts/OFL.txt")

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/fonts/OFL.txt status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "SIL Open Font License") {
		t.Error("GET /static/fonts/OFL.txt body does not name the SIL Open Font License")
	}
}

func TestOtherPathsReturnNotFound(t *testing.T) {
	mux := newMux()
	for _, path := range []string{"/other", "/static/missing.js", "/templates/clock.html", "/static/", "/static/fonts/"} {
		if code := get(mux, path).Code; code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, code, http.StatusNotFound)
		}
	}
}

func TestPageRejectsOtherMethods(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestStaticFileHasETagFromItsContent(t *testing.T) {
	mux := newMux()
	first := get(mux, "/static/clock.js")
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("GET /static/clock.js has no ETag")
	}
	if got := first.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("GET /static/clock.js Cache-Control = %q, want %q", got, "no-cache")
	}
	if other := get(mux, "/static/clock.css").Header().Get("ETag"); other == etag {
		t.Errorf("clock.js and clock.css have the same ETag %s", etag)
	}

	req := httptest.NewRequest(http.MethodGet, "/static/clock.js", nil)
	req.Header.Set("If-None-Match", etag)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Errorf("GET /static/clock.js with If-None-Match status = %d, want %d", rec.Code, http.StatusNotModified)
	}
}
