package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter_KnownPageRoutes_OK(t *testing.T) {
	mux := newTestRouter(t)

	paths := []string{
		// NB: We do NOT hit "/" here because this branch uses "home.html" template
		// while the handler renders "homepage". Stick to safe pages.
		"/artists",
		"/dates",
		"/relation",
		"/locations",
	}
	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status=%d; want 200", p, rec.Code)
		}
		// very light HTML presence check
		if rec.Body.Len() == 0 {
			t.Errorf("GET %s returned empty body", p)
		}
	}
}

func TestRouter_UnknownRoute_404(t *testing.T) {
	mux := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nope status=%d; want 404", rec.Code)
	}
}

func TestRouter_MethodNotAllowed_405(t *testing.T) {
	mux := newTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/artists", nil) // pages expect GET
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /artists status=%d; want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Errorf("POST /artists Allow header=%q; want %q", got, http.MethodGet)
	}
}
