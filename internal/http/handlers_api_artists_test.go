package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/platform"
	"groupie-tracker/internal/render"
)

func newArtistsRouter(t *testing.T, artists []domain.Artist) *http.ServeMux {
	t.Helper()

	// Real renderer (no need to render in these tests but harmless)
	tplDir := filepath.Join("..", "..", "templates")
	ren, err := render.New(tplDir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	cache := platform.NewCache(true)
	// Seed the artists list the handlers expect.
	_, _ = cache.GetOrLoad(context.Background(), "artists:list", time.Minute, func(context.Context) (any, error) {
		return artists, nil
	})

	deps := Deps{
		Client:   &http.Client{Timeout: 2 * time.Second},
		Renderer: ren,
		Cache:    cache,
		CacheTTL: time.Minute,
		Insights: nil,
	}
	return NewRouter(deps)
}

func TestAPIArtists_PaginationAndSorting_OK(t *testing.T) {
	artists := []domain.Artist{
		{ID: 3, Name: "Zeppelin"},
		{ID: 1, Name: "ABBA"},
		{ID: 2, Name: "coldplay"},
	}
	mux := newArtistsRouter(t, artists)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/artists?size=2&page=1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d; want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type=%q; want application/json", ct)
	}

	var body struct {
		Page  int `json:"page"`
		Size  int `json:"size"`
		Total int `json:"total"`
		Items []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if body.Page != 1 || body.Size != 2 || body.Total != 3 {
		t.Errorf("unexpected pagination: %+v", body)
	}

	// Items must be sorted A→Z case-insensitively: ABBA, coldplay, Zeppelin
	if len(body.Items) != 2 {
		t.Fatalf("expected 2 items; got %d", len(body.Items))
	}
	gotNames := []string{body.Items[0].Name, body.Items[1].Name}
	expect := []string{"ABBA", "coldplay"}
	if !equalSliceFold(gotNames, expect) {
		t.Errorf("sorted page1 got %v; want %v", gotNames, expect)
	}
}

func TestAPIArtists_BadFilterCombo_400(t *testing.T) {
	// Any non-empty artists list is fine; handler checks city+country and returns 400.
	mux := newArtistsRouter(t, []domain.Artist{{ID: 1, Name: "A"}})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/artists?city=los_angeles-usa&country=usa", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d; want 400", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"error"`) {
		t.Errorf("expected error envelope, got: %s", got)
	}
}

func TestAPIArtistByID_OK_and_404(t *testing.T) {
	artists := []domain.Artist{
		{ID: 5, Name: "Muse", FirstAlbum: "10-10-2000", Image: "x"},
		{ID: 9, Name: "Blur", FirstAlbum: "1999-01-01", Image: "y"},
	}
	mux := newArtistsRouter(t, artists)

	// OK
	{
		req := httptest.NewRequest(http.MethodGet, "/api/v1/artists/9", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d; want 200", rec.Code)
		}
		var body map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if id, _ := body["id"].(float64); int(id) != 9 {
			t.Errorf("id=%v; want 9", body["id"])
		}
	}

	// Not found
	{
		req := httptest.NewRequest(http.MethodGet, "/api/v1/artists/99", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d; want 404", rec.Code)
		}
	}
}

// Helper: case-insensitive equality of two string slices (order-sensitive).
func equalSliceFold(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	lo := func(s string) string { return strings.ToLower(s) }
	for i := range a {
		if lo(a[i]) != lo(b[i]) {
			return false
		}
	}
	return true
}
