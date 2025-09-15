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

// ---- Shared test transport helpers -----------------------------------------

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

// ---- Tests ------------------------------------------------------------------

func TestAPILocationsByID_Upstream200_OK(t *testing.T) {
	// Fake both Groupie + Nominatim.
	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			switch {
			// Groupie locations endpoint
			case r.URL.Host == "groupietrackers.herokuapp.com" && r.URL.Path == "/api/locations/12":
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

			// Nominatim geocoding endpoint — return an empty array so lat/lng are omitted (handler tolerates this)
			case r.URL.Host == "nominatim.openstreetmap.org" && r.URL.Path == "/search":
				return jsonResp(http.StatusOK, []map[string]string{}), nil
			}

			t.Fatalf("unexpected upstream call: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	// Seed cache with artists so handler can resolve the name without network.
	cache := platform.NewCache(true)
	ctx := context.Background()
	_, _ = cache.GetOrLoad(ctx, "artists:list", time.Hour, func(context.Context) (any, error) {
		return []domain.Artist{{ID: 12, Name: "Test Artist"}}, nil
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
	if len(payload.Points) != 2 || payload.Points[0].Slug == "" || payload.Points[0].City == "" {
		t.Errorf("unexpected points: %#v", payload.Points)
	}
}

func TestAPILocationsByID_Upstream404_BadGateway(t *testing.T) {
	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			switch {
			case r.URL.Host == "groupietrackers.herokuapp.com" && r.URL.Path == "/api/locations/9999":
				return jsonResp(http.StatusNotFound, map[string]string{"error": "not found"}), nil
			case r.URL.Host == "nominatim.openstreetmap.org" && r.URL.Path == "/search":
				// Should not be called in this scenario, but be tolerant.
				return jsonResp(http.StatusOK, []map[string]string{}), nil
			}
			t.Fatalf("unexpected upstream call: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}
	cache := platform.NewCache(true)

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
