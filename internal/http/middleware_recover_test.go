package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"groupie-tracker/internal/render"
)

// Ensures a panic in a downstream handler becomes a 500 response
// with a non-empty HTML body (your error_500 template).
func TestRecoverMiddleware_PanicTo500(t *testing.T) {
	// Real renderer against repo templates
	tplDir := filepath.Join("..", "..", "templates")
	rndr, err := render.New(tplDir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	// A handler that panics
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	// Wrap: recover → (no logging wrapper needed here)
	h := RecoverWithRenderer(rndr)(panicHandler)

	req := httptest.NewRequest(http.MethodGet, "/any", nil)
	rec := httptest.NewRecorder()

	// Must not crash test; should write HTTP 500
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d; want 500", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if ct == "" || ct[:9] != "text/html" {
		t.Errorf("Content-Type=%q; want text/html", ct)
	}
	if rec.Body.Len() == 0 {
		t.Errorf("expected non-empty 500 body")
	}
	_ = time.Second // avoid import pruning on -race
}
