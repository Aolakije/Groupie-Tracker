package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// We only test paths that don't force a cache/HTTP call.
// Case 1: no artist param -> 200
// Case 2: malformed artist -> 404
// (The "numeric but unknown" case would invoke fetch; we skip it to remain upstream-free.)

func TestLocationsPage_NoArtist_OK(t *testing.T) {
	mux := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/locations", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /locations status=%d; want 200", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Errorf("GET /locations returned empty body")
	}
}

func TestLocationsPage_BadArtistParam_404(t *testing.T) {
	mux := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/locations?artist=abc", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /locations?artist=abc status=%d; want 404", rec.Code)
	}
	// Optional: body should contain "Not Found" title or 404 marker
	if got := rec.Body.String(); got == "" {
		t.Errorf("GET /locations?artist=abc returned empty 404 page")
	}
}
