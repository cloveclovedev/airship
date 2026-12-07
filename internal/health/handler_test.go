package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLivezReturnsOK(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler().Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/livez", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /livez status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestLivezRejectsOtherMethods(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler().Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/livez", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /livez status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
