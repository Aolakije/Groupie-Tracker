package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

// Fake transport that serves the specific upstream endpoint used by APILocationsByID.
type fakeRT func(*http.Request) (*http.Response, error)

func (f fakeRT) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResp(status int, v any) *http.Response {
	var b bytes.Buffer
	if v != nil {
		_ = json.NewEncoder(&b).Encode(v)
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Body:       io.NopCloser(bytes.NewReader(b.Bytes())),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
	}
}

// Helper to build a router with injected client/cache.
func newRouterWith(t *testing.T, client *http.Client, cache *platform.Cache) *http.ServeMux {
	t.Helper()
	tplDir := filepath.Join("..", "..", "templates")
	ren, err := render.New(tplDir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}
	deps := Deps{
		Client:   client,
		Renderer: ren,
		Cache:    cache,
		CacheTTL: time.Minute,
		Insights: nil,
	}
	return NewRouter(deps)
}

func TestAPILocationsByID_Upstream200_OK(t *testing.T) {
	// Fake upstream for /api/locations/12
	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "groupietrackers.herokuapp.com" && r.URL.Path == "/api/locations/12" {
				type upstream struct {
					ID        int      `json:"id"`
					Locations []string `json:"locations"`
					Dates     string   `json:"dates"`
				}
				return jsonResp(http.StatusOK, upstream{
					ID:        12,
					Locations: []string{"los_angeles-usa", "paris-france"},
					Dates:     "ignored",
				}), nil
			}
			t.Fatalf("unexpected upstream call: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	// Seed cache with artists so the handler can resolve the name without hitting network.
	cache := platform.NewCache(true)
	ctx := context.Background()
	_, _ = cache.GetOrLoad(ctx, "artists:list", time.Hour, func(ctx context.Context) (any, error) {
		return []domain.Artist{{ID: 12, Name: "Test Artist", Image: ""}}, nil
	})

	mux := newRouterWith(t, client, cache)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/locations/12", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d; want 200. body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type=%q; want application/json", ct)
	}

	var payload struct {
		ID     int `json:"id"`
		Points []struct {
			Slug string  `json:"slug"`
			City string  `json:"city"`
			Lat  float64 `json:"lat"`
			Lng  float64 `json:"lng"`
		} `json:"points"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.ID != 12 {
		t.Errorf("id=%d; want 12", payload.ID)
	}
	// We don't assert actual geocodes; just ensure points exist and carry slugs/labels.
	if len(payload.Points) != 2 || payload.Points[0].Slug == "" || payload.Points[0].City == "" {
		t.Errorf("unexpected points: %#v", payload.Points)
	}
}

func TestAPILocationsByID_Upstream404_BadGateway(t *testing.T) {
	// Your handler maps any non-200 from upstream to 502 (Bad Gateway).
	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "groupietrackers.herokuapp.com" && r.URL.Path == "/api/locations/9999" {
				return jsonResp(http.StatusNotFound, map[string]string{"error": "nope"}), nil
			}
			t.Fatalf("unexpected upstream call: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}
	cache := platform.NewCache(true) // empty is fine; name is optional in handler

	mux := newRouterWith(t, client, cache)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/locations/9999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d; want 502", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"error"`) {
		t.Errorf("expected error envelope, got: %s", got)
	}
}
