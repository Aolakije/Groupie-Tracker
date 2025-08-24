package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"groupie-tracker/internal/domain"
)

func GetArtistLocations(ctx context.Context, client *http.Client, id int) (domain.ArtistLocations, error) {
	u := join("locations", fmt.Sprintf("%d", id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return domain.ArtistLocations{}, fmt.Errorf("build request: %w", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return domain.ArtistLocations{}, fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return domain.ArtistLocations{}, fmt.Errorf("unexpected status %d from %s", res.StatusCode, u)
	}

	var out domain.ArtistLocations
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return domain.ArtistLocations{}, fmt.Errorf("decode %s: %w", u, err)
	}
	return out, nil
}
