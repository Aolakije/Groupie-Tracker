package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"groupie-tracker/internal/domain"
	"net/http"
	"strings"
)

func GetTeasers(ctx context.Context, client *http.Client) ([]domain.Teaser, error) {
	const teasersURL = "https://nobleenia.github.io/groupietracker-teasers/data.json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, teasersURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from teasers/data.json", res.StatusCode)
	}

	// Content-Type sanity: allow application/json or */*+json
	if ct := res.Header.Get("Content-Type"); ct != "" {
		ctLower := strings.ToLower(ct)
		if !strings.Contains(ctLower, "application/json") && !strings.Contains(ctLower, "+json") {
			return nil, fmt.Errorf("unexpected content-type %q; expected application/json", ct)
		}
	}

	var raw []domain.Teaser
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode teasers: %w", err)
	}

	out := make([]domain.Teaser, 0, len(raw))
	for _, t := range raw {
		if t.ID == 0 {
			continue
		}
		t.Name = strings.TrimSpace(t.Name)
		t.Teaser = strings.TrimSpace(t.Teaser)
		t.Image = strings.TrimSpace(t.Image)

		t.Genres = trimAndFilter(t.Genres)
		t.TopSongs = trimAndFilter(t.TopSongs)

		out = append(out, t)
	}
	return out, nil
}

func trimAndFilter(vals []string) []string {
	dst := vals[:0]
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" {
			dst = append(dst, v)
		}
	}
	return dst
}
