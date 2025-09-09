package server

import (
	"net/http"
	"strings"
	"time"

	"groupie-tracker/internal/platform"
	"groupie-tracker/internal/render"
	"groupie-tracker/internal/service"
)

// Deps wires external dependencies into the router
type Deps struct {
	Client   *http.Client
	Renderer *render.Renderer
	Cache    *platform.Cache
	CacheTTL time.Duration
	Insights *service.InsightsEngine
}

type handlers struct {
	d Deps
}

// NewRouter registers all routes
func NewRouter(d Deps) *http.ServeMux {
	mux := http.NewServeMux()
	h := &handlers{d: d}

	// Pages (SSR shells – placeholders for now)
	mux.HandleFunc("/", h.Home) // GET /
	mux.HandleFunc("/slides", h.SlidesPage)
	mux.HandleFunc("/artists", h.ArtistsPage)      // GET /artists
	mux.HandleFunc("/artist/", h.ArtistDetailPage) // GET /artist/{id}
	mux.HandleFunc("/dates", h.DatesPage)          // GET /dates
	mux.HandleFunc("/locations", h.LocationsPage)
	mux.HandleFunc("/relation", h.RelationPage)

	// JSON API (stubs returning { "ok": true } for now)
	mux.HandleFunc("/api/v1/featured-artists", h.APIFeaturedArtists)
	mux.HandleFunc("/api/v1/artists", h.APIArtists)
	mux.HandleFunc("/api/v1/artists/", h.APIArtistRouter) // /api/v1/artists/{id}
	mux.HandleFunc("/api/v1/locations/", h.APILocationsByID)
	mux.HandleFunc("/api/v1/dates/explore", h.APIDatesExplore)
	mux.HandleFunc("/api/v1/lookup/artist-names", h.APILookupArtistNames)
	mux.HandleFunc("/api/v1/locations/explore", h.APILocationsExplore)
	mux.HandleFunc("/api/v1/lookup/artists-by-date", h.APILookupArtistsByDate)
	mux.HandleFunc("/api/v1/lookup/artists-by-location", h.APILookupArtistsByLocation)

	// Health
	mux.HandleFunc("/health", health)

	// NotFound: ServeMux will 404 anything unregistered; we’ll render a template later.
	return mux
}

// Simple dynamic dispatcher for /api/v1/artists/*
func (h *handlers) APIArtistRouter(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/") // ["api","v1","artists","{id}","relation"|"insights"?]
	if len(parts) < 4 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "artist path missing id")
		return
	}
	if len(parts) >= 5 {
		switch parts[4] {
		case "relation":
			h.APIArtistRelationByID(w, r)
			return
		case "insights":
			h.APIArtistInsights(w, r)
			return
		}
	}
	h.APIArtistByID(w, r)
}
