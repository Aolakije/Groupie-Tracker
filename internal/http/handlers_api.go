package server

import (
	"context"
	"encoding/json"
	"fmt"
	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/fetch"
	"groupie-tracker/internal/service"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// GET /api/v1/featured-artists
func (h *handlers) APIFeaturedArtists(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	limit := 12
	if s := strings.TrimSpace(r.URL.Query().Get("limit")); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid limit")
			return
		}
		if n < 1 {
			n = 1
		}
		if n > 24 {
			n = 24
		}
		limit = n
	}

	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	teasersAny, err := h.d.Cache.GetOrLoad(ctx, "teasers:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetTeasers(ctx, h.d.Client)
	})
	if err != nil {
		// Continue without teasers if fetch fails; stale-on-error may still supply a value.
		teasersAny = []domain.Teaser{}
	}
	teasers, _ := teasersAny.([]domain.Teaser)
	tByID := make(map[int]domain.Teaser, len(teasers))
	for _, t := range teasers {
		tByID[t.ID] = t
	}

	if limit > len(artists) {
		limit = len(artists)
	}
	items := make([]map[string]any, 0, limit)

	for i := 0; i < limit; i++ {
		a := artists[i]
		firstISO := ""
		if iso, err := service.NormalizeDate(a.FirstAlbum); err == nil {
			firstISO = iso
		}

		teaser := tByID[a.ID]
		image := a.Image
		if teaser.Image != "" {
			image = teaser.Image
		}

		items = append(items, map[string]any{
			"id":    a.ID,
			"name":  a.Name,
			"image": image,
			"highlight": map[string]any{
				"member_count":  len(a.Members),
				"creation_year": a.CreationDate,
				"first_album":   firstISO,
				"teaser":        teaser.Teaser,
				"genres":        teaser.Genres,
				"top_songs":     teaser.TopSongs,
			},
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// GET /api/v1/artists (filters + pagination)
func (h *handlers) APIArtists(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	// Params
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))
	yearMin := parseIntOr(r.URL.Query().Get("year_min"), -1)
	yearMax := parseIntOr(r.URL.Query().Get("year_max"), -1)
	membersEq := parseIntOr(r.URL.Query().Get("members"), -1)
	page := parseIntOr(r.URL.Query().Get("page"), 1)
	size := parseIntOr(r.URL.Query().Get("size"), 24)
	if size < 1 {
		size = 1
	}
	if size > 60 {
		size = 60
	}
	if page < 1 {
		page = 1
	}

	// Filter
	filtered := make([]domain.Artist, 0, len(artists))
	for _, a := range artists {
		if q != "" && !strings.Contains(strings.ToLower(a.Name), q) {
			continue
		}
		if yearMin >= 0 && a.CreationDate < yearMin {
			continue
		}
		if yearMax >= 0 && a.CreationDate > yearMax {
			continue
		}
		if membersEq >= 0 && len(a.Members) != membersEq {
			continue
		}
		filtered = append(filtered, a)
	}

	// Sort A→Z by name (case-insensitive)
	sort.SliceStable(filtered, func(i, j int) bool {
		return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name)
	})

	total := len(filtered)

	// Pagination
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	pageItems := filtered[start:end]

	// Map to small cards
	out := make([]map[string]any, 0, len(pageItems))
	for _, a := range pageItems {
		out = append(out, map[string]any{
			"id":            a.ID,
			"name":          a.Name,
			"image":         a.Image,
			"creation_year": a.CreationDate,
			"member_count":  len(a.Members),
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"page":  page,
		"size":  size,
		"total": total,
		"items": out,
	})
}

// GET /api/v1/artists/{id}
func (h *handlers) APIArtistByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, ok := extractArtistID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "artist id missing")
		return
	}

	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	for _, a := range artists {
		if a.ID == id {
			firstISO := ""
			if iso, err := service.NormalizeDate(a.FirstAlbum); err == nil {
				firstISO = iso
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"id":                a.ID,
				"name":              a.Name,
				"image":             a.Image,
				"members":           a.Members,
				"creation_year":     a.CreationDate,
				"first_album_raw":   a.FirstAlbum,
				"first_album_iso":   firstISO,
				"locations_url":     a.LocationsURL,
				"concert_dates_url": a.ConcertDatesURL,
				"relations_url":     a.RelationsURL,
			})
			return
		}
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "artist not found")
}

func (h *handlers) APIDatesExplore(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func (h *handlers) APILocationsExplore(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func (h *handlers) APILookupArtistsByDate(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func (h *handlers) APILookupArtistsByLocation(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

// GET /api/v1/artists/{id}/relation
func (h *handlers) APIArtistRelationByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, ok := extractArtistID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "artist id missing")
		return
	}

	// Load relation via cache
	key := fmt.Sprintf("artist:%d:relation", id)
	relAny, err := h.d.Cache.GetOrLoad(ctx, key, h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtistRelation(ctx, h.d.Client, id)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	rel := relAny.(domain.ArtistRelation)

	// Optional: get artist name for response
	artistsAny, _ := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	name := ""
	if artistsAny != nil {
		for _, a := range artistsAny.([]domain.Artist) {
			if a.ID == id {
				name = a.Name
				break
			}
		}
	}

	// Build clean mapping: city label + ISO dates (sorted desc)
	type cityMap struct {
		City  string   `json:"city"`
		Slug  string   `json:"slug"`
		Dates []string `json:"dates"`
	}
	mapping := make([]cityMap, 0, len(rel.DatesLocations))
	for slug, dates := range rel.DatesLocations {
		iso := make([]string, 0, len(dates))
		for _, d := range dates {
			if s, err := service.NormalizeDate(d); err == nil {
				iso = append(iso, s)
			}
		}
		// Sort dates desc (most recent first)
		sort.Slice(iso, func(i, j int) bool { return iso[i] > iso[j] })
		mapping = append(mapping, cityMap{
			City:  service.LocationLabel(slug),
			Slug:  slug,
			Dates: iso,
		})
	}
	// Sort cities by appearances desc, then A→Z
	sort.Slice(mapping, func(i, j int) bool {
		if len(mapping[i].Dates) != len(mapping[j].Dates) {
			return len(mapping[i].Dates) > len(mapping[j].Dates)
		}
		return strings.ToLower(mapping[i].City) < strings.ToLower(mapping[j].City)
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"id":      id,
		"name":    name,
		"mapping": mapping,
	})
}

func (h *handlers) ArtistsPrefix(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/relation") {
		h.APIArtistRelationByID(w, r)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/relations") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "use /relation")
		return
	}
	h.APIArtistByID(w, r)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

func parseIntOr(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func extractArtistID(path string) (int, bool) {
	// /api/v1/artists/{id} or /api/v1/artists/{id}/relation
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 {
		return 0, false
	}
	idStr := parts[3]
	// if there is a 5th part "relation", id is still parts[3]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, false
	}
	return id, true
}
