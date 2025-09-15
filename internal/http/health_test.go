package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"groupie-tracker/internal/platform"
	"groupie-tracker/internal/render"
)

func newTestRouter(t *testing.T) *http.ServeMux {
	t.Helper()

	// Use real renderer against your repo templates
	tplDir := filepath.Join("..", "..", "templates") // internal/http → ../../templates
	ren, err := render.New(tplDir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	deps := Deps{
		Client:   &http.Client{Timeout: 2 * time.Second},
		Renderer: ren,
		Cache:    platform.NewCache(false), // disabled to avoid accidental network in tests
		CacheTTL: time.Second,
		Insights: nil,
	}
	return NewRouter(deps)
}

func TestHealthEndpoint_OK(t *testing.T) {
	mux := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status=%d, want 200", rec.Code)
	}
	// keep assertion light; body may vary but should not be empty
	if rec.Body.Len() == 0 {
		t.Errorf("GET /health returned empty body")
	}
}
