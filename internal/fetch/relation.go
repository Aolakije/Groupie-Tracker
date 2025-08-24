package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"groupie-tracker/internal/domain"
)

func GetArtistRelation(ctx context.Context, client *http.Client, id int) (domain.ArtistRelation, error) {
	u := join("relation", fmt.Sprintf("%d", id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return domain.ArtistRelation{}, fmt.Errorf("build request: %w", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return domain.ArtistRelation{}, fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return domain.ArtistRelation{}, fmt.Errorf("unexpected status %d from %s", res.StatusCode, u)
	}

	var out domain.ArtistRelation
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return domain.ArtistRelation{}, fmt.Errorf("decode %s: %w", u, err)
	}
	return out, nil
}
