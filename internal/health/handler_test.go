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

// get returns the status of a GET request for path on mux.
func get(mux *http.ServeMux, path string) int {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func TestReadyzFailsUntilReady(t *testing.T) {
	mux := http.NewServeMux()
	h := NewHandler()
	h.Register(mux)

	if got := get(mux, "/readyz"); got != http.StatusServiceUnavailable {
		t.Fatalf("GET /readyz before ready status = %d, want %d", got, http.StatusServiceUnavailable)
	}

	h.SetReady()

	if got := get(mux, "/readyz"); got != http.StatusOK {
		t.Fatalf("GET /readyz after ready status = %d, want %d", got, http.StatusOK)
	}
}

func TestLivezReturnsOKInBothStates(t *testing.T) {
	mux := http.NewServeMux()
	h := NewHandler()
	h.Register(mux)

	if got := get(mux, "/livez"); got != http.StatusOK {
		t.Fatalf("GET /livez before ready status = %d, want %d", got, http.StatusOK)
	}

	h.SetReady()

	if got := get(mux, "/livez"); got != http.StatusOK {
		t.Fatalf("GET /livez after ready status = %d, want %d", got, http.StatusOK)
	}
}

func TestReadyzRejectsOtherMethods(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler().Register(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/readyz", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /readyz status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
