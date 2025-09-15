package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"groupie-tracker/internal/domain"
)

// ---- Test HTTP transport ----------------------------------------------------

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
		Header:     make(http.Header),
	}
}

// host/path helpers for Groupie endpoints used by this package.
func isArtists(r *http.Request) bool {
	return r.URL.Host == "groupietrackers.herokuapp.com" && r.URL.Path == "/api/artists"
}
func isDates(r *http.Request) bool {
	return r.URL.Host == "groupietrackers.herokuapp.com" && strings.HasPrefix(r.URL.Path, "/api/dates/")
}
func isLocs(r *http.Request) bool {
	return r.URL.Host == "groupietrackers.herokuapp.com" && strings.HasPrefix(r.URL.Path, "/api/locations/")
}
func isRelation(r *http.Request) bool {
	return r.URL.Host == "groupietrackers.herokuapp.com" && strings.HasPrefix(r.URL.Path, "/api/relation/")
}

// ---- Tests ------------------------------------------------------------------

func TestGetArtists_OK(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if isArtists(r) {
				return jsonResp(http.StatusOK, []domain.Artist{
					{ID: 1, Name: "ABand", Image: "x"},
					{ID: 2, Name: "ZBand", Image: "y"},
				}), nil
			}
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	artists, err := GetArtists(context.Background(), client)
	if err != nil {
		t.Fatalf("GetArtists error: %v", err)
	}
	if len(artists) != 2 || artists[0].ID != 1 || artists[1].ID != 2 {
		t.Fatalf("unexpected artists: %#v", artists)
	}
}

func TestGetArtistDates_OK(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if isDates(r) {
				return jsonResp(http.StatusOK, domain.ArtistDates{ID: 7, Dates: []string{"10-03-2019", "2019-04-01"}}), nil
			}
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	got, err := GetArtistDates(context.Background(), client, 7)
	if err != nil {
		t.Fatalf("GetArtistDates error: %v", err)
	}
	if got.ID != 7 || len(got.Dates) != 2 {
		t.Fatalf("unexpected dates: %#v", got)
	}
}

func TestGetArtistLocations_Non200(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if isLocs(r) {
				return jsonResp(http.StatusBadGateway, map[string]string{"oops": "upstream"}), nil
			}
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	_, err := GetArtistLocations(context.Background(), client, 9)
	if err == nil {
		t.Fatalf("expected error on non-200 from upstream")
	}
	if !strings.Contains(err.Error(), "unexpected status") {
		t.Errorf("error should mention unexpected status, got: %v", err)
	}
}

func TestGetArtistRelation_OK(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: fakeRT(func(r *http.Request) (*http.Response, error) {
			if isRelation(r) {
				return jsonResp(http.StatusOK, domain.ArtistRelation{
					ID:             3,
					DatesLocations: map[string][]string{"los_angeles-usa": {"2019-01-01"}},
				}), nil
			}
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
			return nil, nil
		}),
	}

	got, err := GetArtistRelation(context.Background(), client, 3)
	if err != nil {
		t.Fatalf("GetArtistRelation error: %v", err)
	}
	if got.ID != 3 || len(got.DatesLocations) != 1 {
		t.Fatalf("unexpected relation: %#v", got)
	}
}
