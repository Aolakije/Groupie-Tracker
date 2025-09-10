package server

import (
	"context"
	"encoding/json"
	"fmt"
	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/fetch"
	"groupie-tracker/internal/service"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// GET /api/v1/featured-artists
func (h *handlers) APIFeaturedArtists(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// limit param (1..24), default 12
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

	// Live artists
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	// Teasers (optional)
	teasersAny, err := h.d.Cache.GetOrLoad(ctx, "teasers:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetTeasers(ctx, h.d.Client)
	})
	if err != nil {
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

		// HERO image (unchanged behavior): prefer teaser image; fallback to upstream
		heroImage := a.Image
		if teaser.Image != "" {
			heroImage = teaser.Image
		}

		// PREVIEW image: the upstream Groupie image (small thumb)
		smallImage := a.Image
		if smallImage == "" {
			// very defensive fallback to hero to avoid empty field
			smallImage = heroImage
		}

		items = append(items, map[string]any{
			"id":          a.ID,
			"name":        a.Name,
			"image":       heroImage,  // big hero (backwards compatible)
			"image_small": smallImage, // NEW: preview/thumb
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

	// --- NEW params (keep existing) ---
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))
	yearMin := parseIntOr(r.URL.Query().Get("year_min"), -1)
	yearMax := parseIntOr(r.URL.Query().Get("year_max"), -1)
	membersEq := parseIntOr(r.URL.Query().Get("members"), -1)

	// NEW: relations-aware filters
	idEq := parseIntOr(r.URL.Query().Get("id"), -1)
	city := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("city")))       // city slug e.g. "los_angeles-usa"
	country := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("country"))) // country slug e.g. "usa"
	concertYear := parseIntOr(r.URL.Query().Get("concert_year"), -1)
	hasConcerts := parseBoolish(r.URL.Query().Get("has_concerts"))

	// paging (unchanged)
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

	// optional: reject conflicting location filters
	if city != "" && country != "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "provide at most one of: city or country")
		return
	}

	// Filter
	filtered := make([]domain.Artist, 0, len(artists))
	for _, a := range artists {
		// existing attribute filters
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
		// NEW: id filter
		if idEq >= 0 && a.ID != idEq {
			continue
		}

		// If any relations-aware filters are present, load relation once (cached)
		if city != "" || country != "" || concertYear >= 0 || hasConcerts {
			key := fmt.Sprintf("artist:%d:relation", a.ID)
			relAny, relErr := h.d.Cache.GetOrLoad(ctx, key, h.d.CacheTTL, func(ctx context.Context) (any, error) {
				return fetch.GetArtistRelation(ctx, h.d.Client, a.ID)
			})
			if relErr != nil || relAny == nil {
				// If we can't load relation and the user asked for relations-based filtering, skip
				continue
			}
			rel := relAny.(domain.ArtistRelation)

			// has_concerts
			if hasConcerts && len(rel.DatesLocations) == 0 {
				continue
			}

			// city filter
			if city != "" {
				foundCity := false
				for slug := range rel.DatesLocations {
					if strings.ToLower(slug) == city {
						foundCity = true
						break
					}
				}
				if !foundCity {
					continue
				}
			}

			// country filter
			if country != "" {
				foundCountry := false
				for slug := range rel.DatesLocations {
					parts := strings.Split(slug, "-")
					if len(parts) >= 2 && strings.ToLower(parts[len(parts)-1]) == country {
						foundCountry = true
						break
					}
				}
				if !foundCountry {
					continue
				}
			}

			// concert_year filter
			if concertYear >= 0 {
				matchYear := false
				yStr := fmt.Sprintf("%04d", concertYear)
				for _, raws := range rel.DatesLocations {
					for _, raw := range raws {
						if iso, err := service.NormalizeDate(raw); err == nil && len(iso) >= 4 && iso[:4] == yStr {
							matchYear = true
							break
						}
					}
					if matchYear {
						break
					}
				}
				if !matchYear {
					continue
				}
			}
		}

		filtered = append(filtered, a)
	}

	// Sort A→Z by name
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

// GET /api/v1/locations/{id}
func (h *handlers) APILocationsByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	id, ok := extractIDFromTail(r.URL.Path) // works for .../locations/{id}
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "id missing")
		return
	}

	// Fetch upstream locations (cache result)
	type upstreamLocations struct {
		ID        int      `json:"id"`
		Locations []string `json:"locations"`
		DatesURL  string   `json:"dates"` // not used here
	}
	cacheKey := fmt.Sprintf("artist:%d:locations:raw", id)
	locAny, err := h.d.Cache.GetOrLoad(ctx, cacheKey, h.d.CacheTTL, func(ctx context.Context) (any, error) {
		u := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/locations/%d", id)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		req.Header.Set("User-Agent", "groupie-tracker/1.0 (+https://localhost)") // be polite
		resp, err := h.d.Client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("upstream: %s", resp.Status)
		}
		var up upstreamLocations
		if err := json.NewDecoder(resp.Body).Decode(&up); err != nil {
			return nil, err
		}
		return up, nil
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	up := locAny.(upstreamLocations)

	// Optional: get artist name (nice to have)
	name := ""
	if artistsAny, _ := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	}); artistsAny != nil {
		for _, a := range artistsAny.([]domain.Artist) {
			if a.ID == id {
				name = a.Name
				break
			}
		}
	}

	// Build response with server-side geocoding (cached for 30 days via h.geocodeSlug)
	type point struct {
		Slug string  `json:"slug"`
		City string  `json:"city"` // pretty label e.g. "Los Angeles, USA"
		Lat  float64 `json:"lat,omitempty"`
		Lng  float64 `json:"lng,omitempty"`
	}
	points := make([]point, 0, len(up.Locations))
	for _, slug := range up.Locations {
		label := service.LocationLabel(slug)
		lat, lng, err := h.geocodeSlug(ctx, slug)
		if err != nil {
			// keep the item (client can fallback), but without coords
			points = append(points, point{Slug: slug, City: label})
			continue
		}
		points = append(points, point{Slug: slug, City: label, Lat: lat, Lng: lng})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":         id,
		"name":       name,
		"points":     points,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// GET /api/v1/dates/explore
// Query:
//
//	from,to (YYYY-MM-DD)  OR  year (YYYY) [, month (MM)]
//	group = year | month | day   (default: month)
func (h *handlers) APIDatesExplore(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	grp := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("group")))
	if grp == "" {
		grp = "month"
	}
	if grp != "year" && grp != "month" && grp != "day" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "group must be year|month|day")
		return
	}

	from, to, okRange, err := parseDateRangeFromQuery(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	// Load all artists (cached)
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	// Build buckets: bucketKey -> set(artistID)
	type artistMini struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	artistsByID := make(map[int]artistMini, len(artists))
	for _, a := range artists {
		artistsByID[a.ID] = artistMini{ID: a.ID, Name: a.Name, Image: a.Image}
	}

	bucketArtists := make(map[string]map[int]struct{})
	// Also track raw counts of events (artist-date pairs) per bucket
	bucketCounts := make(map[string]int)

	for _, a := range artists {
		// Load dates for artist (cached)
		key := fmt.Sprintf("artist:%d:dates", a.ID)
		dAny, err := h.d.Cache.GetOrLoad(ctx, key, h.d.CacheTTL, func(ctx context.Context) (any, error) {
			return fetch.GetArtistDates(ctx, h.d.Client, a.ID)
		})
		if err != nil {
			// Skip this artist on error; stale-on-error may still serve a value
			continue
		}
		d := dAny.(domain.ArtistDates)

		for _, raw := range d.Dates {
			iso, err := service.NormalizeDate(raw) // "YYYY-MM-DD"
			if err != nil {
				// tolerate odd inputs: try best-effort fallback
				iso = strings.TrimSpace(strings.TrimPrefix(raw, "*"))
				if len(iso) != 10 {
					continue
				}
			}
			if okRange {
				if iso < from || iso > to {
					continue
				}
			}
			// Determine bucket key
			var key string
			switch grp {
			case "year":
				key = iso[:4] // YYYY
			case "month":
				key = iso[:7] // YYYY-MM
			case "day":
				key = iso // YYYY-MM-DD
			}
			if _, ok := bucketArtists[key]; !ok {
				bucketArtists[key] = make(map[int]struct{}, 1)
			}
			if _, ok := bucketArtists[key][a.ID]; !ok {
				bucketArtists[key][a.ID] = struct{}{}
			}
			bucketCounts[key]++
		}
	}

	// Sort bucket keys ascending
	keys := make([]string, 0, len(bucketArtists))
	for k := range bucketArtists {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	type bucket struct {
		Key         string       `json:"key"`
		Label       string       `json:"label"`
		CountEvents int          `json:"count_events"`
		Artists     []artistMini `json:"artists"`
	}
	out := make([]bucket, 0, len(keys))

	for _, k := range keys {
		set := bucketArtists[k]
		alist := make([]artistMini, 0, len(set))
		for id := range set {
			alist = append(alist, artistsByID[id])
		}
		// Sort artists A→Z
		sort.Slice(alist, func(i, j int) bool { return strings.ToLower(alist[i].Name) < strings.ToLower(alist[j].Name) })

		out = append(out, bucket{
			Key:         k,
			Label:       bucketLabel(k, grp),
			CountEvents: bucketCounts[k],
			Artists:     alist,
		})
	}

	resp := map[string]any{
		"filters": map[string]any{
			"from":  from,
			"to":    to,
			"group": grp,
		},
		"buckets":    out,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /api/v1/locations/explore
// Query:
//
//	group = country | city  (default: country)
//	country = <slug> (optional filter)
//	city    = <slug> (optional filter)
func (h *handlers) APILocationsExplore(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	group := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("group")))
	if group == "" {
		group = "country"
	}
	if group != "country" && group != "city" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "group must be country|city")
		return
	}
	filterCountry := strings.TrimSpace(r.URL.Query().Get("country"))
	filterCity := strings.TrimSpace(r.URL.Query().Get("city"))

	// Load all artists
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	type artistMini struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}

	artistsByID := make(map[int]artistMini, len(artists))
	for _, a := range artists {
		artistsByID[a.ID] = artistMini{ID: a.ID, Name: a.Name, Image: a.Image}
	}

	// buckets
	type bucket struct {
		Key         string       `json:"key"`
		Label       string       `json:"label"`
		CitiesCount int          `json:"cities_count,omitempty"`
		Artists     []artistMini `json:"artists"`
	}

	// bucketKey -> set(artistID)
	bucketArtists := make(map[string]map[int]struct{})
	// For "country" group, also track unique cities per country
	countryCitySet := make(map[string]map[string]struct{})

	for _, a := range artists {
		// relation for each artist
		key := fmt.Sprintf("artist:%d:relation", a.ID)
		relAny, err := h.d.Cache.GetOrLoad(ctx, key, h.d.CacheTTL, func(ctx context.Context) (any, error) {
			return fetch.GetArtistRelation(ctx, h.d.Client, a.ID)
		})
		if err != nil || relAny == nil {
			continue
		}
		rel := relAny.(domain.ArtistRelation)

		for slug := range rel.DatesLocations {
			// city slug looks like "los_angeles-usa"
			parts := strings.Split(slug, "-")
			if len(parts) < 2 {
				continue
			}
			countrySlug := parts[len(parts)-1]

			if group == "city" {
				if filterCity != "" && slug != filterCity {
					continue
				}
				if _, ok := bucketArtists[slug]; !ok {
					bucketArtists[slug] = make(map[int]struct{})
				}
				bucketArtists[slug][a.ID] = struct{}{}
			} else { // country
				if filterCountry != "" && countrySlug != filterCountry {
					continue
				}
				if _, ok := bucketArtists[countrySlug]; !ok {
					bucketArtists[countrySlug] = make(map[int]struct{})
				}
				bucketArtists[countrySlug][a.ID] = struct{}{}

				// track cities per country
				if _, ok := countryCitySet[countrySlug]; !ok {
					countryCitySet[countrySlug] = make(map[string]struct{})
				}
				countryCitySet[countrySlug][slug] = struct{}{}
			}
		}
	}

	// sort buckets by label
	keys := make([]string, 0, len(bucketArtists))
	for k := range bucketArtists {
		keys = append(keys, k)
	}

	// build result
	out := make([]bucket, 0, len(keys))
	for _, k := range keys {
		set := bucketArtists[k]
		alist := make([]artistMini, 0, len(set))
		for id := range set {
			alist = append(alist, artistsByID[id])
		}
		sort.Slice(alist, func(i, j int) bool { return strings.ToLower(alist[i].Name) < strings.ToLower(alist[j].Name) })

		var label string
		if group == "city" {
			label = service.LocationLabel(k) // city slug -> "City, COUNTRY"
		} else {
			label = service.CountryLabel(k) // "usa" -> "USA", "new_zealand" -> "New Zealand"
		}

		b := bucket{
			Key:     k,
			Label:   label,
			Artists: alist,
		}
		if group == "country" {
			b.CitiesCount = len(countryCitySet[k])
		}
		out = append(out, b)
	}

	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label) })

	writeJSON(w, http.StatusOK, map[string]any{
		"buckets":    out,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// GET /api/v1/lookup/artists-by-date?date=YYYY-MM-DD
func (h *handlers) APILookupArtistsByDate(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "date is required (YYYY-MM-DD)")
		return
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "date must be YYYY-MM-DD")
		return
	}

	// Load base artists (cached)
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	type artistMini struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}

	// Scan per-artist relation (preferred), fallback to dates
	out := make([]artistMini, 0, 16)
	for _, a := range artists {
		// relation
		keyRel := fmt.Sprintf("artist:%d:relation", a.ID)
		relAny, relErr := h.d.Cache.GetOrLoad(ctx, keyRel, h.d.CacheTTL, func(ctx context.Context) (any, error) {
			return fetch.GetArtistRelation(ctx, h.d.Client, a.ID)
		})
		found := false
		if relErr == nil && relAny != nil {
			rel := relAny.(domain.ArtistRelation)
		outer:
			for _, raws := range rel.DatesLocations {
				for _, raw := range raws {
					if iso, err := service.NormalizeDate(raw); err == nil && iso == date {
						found = true
						break outer
					}
				}
			}
		}
		if !found {
			// fallback to plain dates if relation was empty/unavailable
			keyDates := fmt.Sprintf("artist:%d:dates", a.ID)
			dAny, dErr := h.d.Cache.GetOrLoad(ctx, keyDates, h.d.CacheTTL, func(ctx context.Context) (any, error) {
				return fetch.GetArtistDates(ctx, h.d.Client, a.ID)
			})
			if dErr == nil && dAny != nil {
				d := dAny.(domain.ArtistDates)
				for _, raw := range d.Dates {
					if iso, err := service.NormalizeDate(raw); err == nil && iso == date {
						found = true
						break
					}
				}
			}
		}
		if found {
			out = append(out, artistMini{ID: a.ID, Name: a.Name, Image: a.Image})
		}
	}

	// Sort A→Z
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })

	writeJSON(w, http.StatusOK, map[string]any{
		"date":       date,
		"count":      len(out),
		"items":      out,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// GET /api/v1/lookup/artists-by-location?city=slug | country=slug
func (h *handlers) APILookupArtistsByLocation(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	city := strings.TrimSpace(r.URL.Query().Get("city"))
	country := strings.TrimSpace(r.URL.Query().Get("country"))
	if (city == "" && country == "") || (city != "" && country != "") {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "provide exactly one of: city or country")
		return
	}
	city = strings.ToLower(city)
	country = strings.ToLower(country)

	// Load base artists (cached)
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	type artistMini struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}

	out := make([]artistMini, 0, 32)
	for _, a := range artists {
		keyRel := fmt.Sprintf("artist:%d:relation", a.ID)
		relAny, relErr := h.d.Cache.GetOrLoad(ctx, keyRel, h.d.CacheTTL, func(ctx context.Context) (any, error) {
			return fetch.GetArtistRelation(ctx, h.d.Client, a.ID)
		})
		if relErr != nil || relAny == nil {
			continue
		}
		rel := relAny.(domain.ArtistRelation)

		match := false
		if city != "" {
			for slug := range rel.DatesLocations {
				if strings.ToLower(slug) == city {
					match = true
					break
				}
			}
		} else {
			// country
			for slug := range rel.DatesLocations {
				parts := strings.Split(slug, "-")
				if len(parts) >= 2 {
					c := strings.ToLower(parts[len(parts)-1])
					if c == country {
						match = true
						break
					}
				}
			}
		}
		if match {
			out = append(out, artistMini{ID: a.ID, Name: a.Name, Image: a.Image})
		}
	}

	// Sort A→Z
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })

	resp := map[string]any{
		"count":      len(out),
		"items":      out,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	}
	if city != "" {
		resp["city"] = city
		resp["city_label"] = service.LocationLabel(city)
	} else {
		resp["country"] = country
		resp["country_label"] = service.CountryLabel(country)
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /api/v1/artists/{id}/insights
func (h *handlers) APIArtistInsights(w http.ResponseWriter, r *http.Request) {
	id, ok := extractArtistID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "artist id missing")
		return
	}
	// ensure engine exists
	if h.d.Insights == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "insights engine not available")
		return
	}

	// Context for this request (8s)
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	reqID := fmt.Sprintf("%d-%d", id, time.Now().UnixNano())
	respCh := make(chan service.Result, 1)

	job := service.Job{
		ReqID:    reqID,
		ArtistID: id,
		Ctx:      ctx,
		Resp:     respCh,
	}

	if ok := h.d.Insights.Submit(job); !ok {
		writeError(w, http.StatusServiceUnavailable, "QUEUE_FULL", "too many concurrent insight requests")
		return
	}

	select {
	case res := <-respCh:
		if res.Err != nil {
			writeError(w, http.StatusBadGateway, "INSIGHTS_ERROR", res.Err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res.Data)
	case <-ctx.Done():
		writeError(w, http.StatusGatewayTimeout, "TIMEOUT", "insights computation timed out")
	}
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
		Lat   float64  `json:"lat,omitempty"`
		Lng   float64  `json:"lng,omitempty"`
	}
	mapping := make([]cityMap, 0, len(rel.DatesLocations))
	for slug, dates := range rel.DatesLocations {
		iso := make([]string, 0, len(dates))
		for _, d := range dates {
			if s, err := service.NormalizeDate(d); err == nil {
				iso = append(iso, s)
			}
		}
		sort.Slice(iso, func(i, j int) bool { return iso[i] > iso[j] })

		var lat, lng float64
		if vLat, vLng, err := h.geocodeSlug(ctx, slug); err == nil {
			lat, lng = vLat, vLng
		}

		mapping = append(mapping, cityMap{
			City:  service.LocationLabel(slug),
			Slug:  slug,
			Dates: iso,
			Lat:   lat,
			Lng:   lng,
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

// ---- server-side geocode with cache (30 days) ----
func (h *handlers) geocodeSlug(ctx context.Context, slug string) (float64, float64, error) {
	key := "geo:" + strings.ToLower(strings.TrimSpace(slug))
	anyVal, err := h.d.Cache.GetOrLoad(ctx, key, 30*24*time.Hour, func(ctx context.Context) (any, error) {
		q := service.LocationLabel(slug) // "City, COUNTRY"
		u := "https://nominatim.openstreetmap.org/search?format=json&limit=1&q=" + url.QueryEscape(q)

		req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
		// Nominatim policy: identify your app
		req.Header.Set("User-Agent", "groupie-tracker/1.0 (+https://localhost)")
		resp, err := h.d.Client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("nominatim: %s", resp.Status)
		}
		var items []struct {
			Lat string `json:"lat"`
			Lon string `json:"lon"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return nil, fmt.Errorf("not found")
		}
		lat, _ := strconv.ParseFloat(items[0].Lat, 64)
		lng, _ := strconv.ParseFloat(items[0].Lon, 64)
		return [2]float64{lat, lng}, nil
	})
	if err != nil {
		return 0, 0, err
	}
	p := anyVal.([2]float64)
	return p[0], p[1], nil
}

// GET /api/v1/lookup/artist-names?query=so&limit=20
func (h *handlers) APILookupArtistNames(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))
	limit := parseIntOr(r.URL.Query().Get("limit"), 20)
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}

	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_BAD_RESPONSE", err.Error())
		return
	}
	artists := artistsAny.([]domain.Artist)

	type item struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	out := make([]item, 0, limit)

	// simple substring match; A→Z
	sort.Slice(artists, func(i, j int) bool {
		return strings.ToLower(artists[i].Name) < strings.ToLower(artists[j].Name)
	})
	for _, a := range artists {
		if q == "" || strings.Contains(strings.ToLower(a.Name), q) {
			out = append(out, item{ID: a.ID, Name: a.Name})
			if len(out) >= limit {
				break
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":      out,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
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

// --- helpers for /api/v1/dates/explore ---

func parseDateRangeFromQuery(q url.Values) (from, to string, ok bool, err error) {
	// from/to take precedence
	f := strings.TrimSpace(q.Get("from"))
	t := strings.TrimSpace(q.Get("to"))
	if f != "" || t != "" {
		if f == "" || t == "" {
			return "", "", false, fmt.Errorf("both from and to must be provided")
		}
		if len(f) != 10 || len(t) != 10 {
			return "", "", false, fmt.Errorf("from/to must be YYYY-MM-DD")
		}
		return f, t, true, nil
	}
	// year/month alternative
	yearS := strings.TrimSpace(q.Get("year"))
	if yearS == "" {
		return "", "", false, nil // no filtering
	}
	year, err := strconv.Atoi(yearS)
	if err != nil || year < 1900 || year > 2100 {
		return "", "", false, fmt.Errorf("invalid year")
	}
	monthS := strings.TrimSpace(q.Get("month"))
	if monthS == "" {
		return fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-12-31", year), true, nil
	}
	month, err := strconv.Atoi(monthS)
	if err != nil || month < 1 || month > 12 {
		return "", "", false, fmt.Errorf("invalid month")
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1)
	return first.Format("2006-01-02"), last.Format("2006-01-02"), true, nil
}

func bucketLabel(key, grp string) string {
	switch grp {
	case "year":
		return key // "YYYY"
	case "month":
		// key "YYYY-MM"
		if t, err := time.Parse("2006-01", key); err == nil {
			return t.Format("January 2006")
		}
		return key
	case "day":
		if t, err := time.Parse("2006-01-02", key); err == nil {
			return t.Format("2 January 2006")
		}
		return key
	default:
		return key
	}
}

// Works for any .../{resource}/{id} – grabs the last segment if it's an int.
func extractIDFromTail(path string) (int, bool) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return 0, false
	}
	id, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return 0, false
	}
	return id, true
}

func parseBoolish(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}
