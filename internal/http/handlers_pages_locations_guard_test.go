package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/platform"
	"groupie-tracker/internal/render"
)

// Build a router with an enabled cache pre-seeded with a small artist list.
// This avoids the page handler calling the network via fetch.GetArtists.
func newRouterWithSeededArtists(t *testing.T, seeded []domain.Artist) *http.ServeMux {
	t.Helper()

	// real renderer
	tplDir := filepath.Join("..", "..", "templates")
	ren, err := render.New(tplDir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	cache := platform.NewCache(true)
	_, _ = cache.GetOrLoad(context.Background(), "artists:list", time.Minute, func(context.Context) (any, error) {
		return seeded, nil
	})

	deps := Deps{
		Client:   &http.Client{Timeout: 2 * time.Second}, // unused here
		Renderer: ren,
		Cache:    cache,
		CacheTTL: time.Minute,
		Insights: nil,
	}
	return NewRouter(deps)
}

// /locations?artist=9999 where 9999 isn't in cache -> 404
func TestLocationsPage_NumericUnknownArtist_404(t *testing.T) {
	// Cache contains IDs 1..3; 9999 should be treated as not found.
	seed := []domain.Artist{
		{ID: 1, Name: "A"}, {ID: 2, Name: "B"}, {ID: 3, Name: "C"},
	}
	mux := newRouterWithSeededArtists(t, seed)

	req := httptest.NewRequest(http.MethodGet, "/locations?artist=9999", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d; want 404", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Errorf("expected themed 404 body")
	}
}
