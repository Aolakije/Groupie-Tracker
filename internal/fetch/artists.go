package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"groupie-tracker/internal/domain"
)

func GetArtists(ctx context.Context, client *http.Client) ([]domain.Artist, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, join("artists"), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from /artists", res.StatusCode)
	}

	var artists []domain.Artist
	if err := json.NewDecoder(res.Body).Decode(&artists); err != nil {
		return nil, fmt.Errorf("decode /artists: %w", err)
	}
	return artists, nil
}
