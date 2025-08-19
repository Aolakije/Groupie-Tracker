package server

import (
	"net/http"
)

// Deps wires external dependencies into the router
type Deps struct {
	Client *http.Client
}

// NewRouter registers all routes
func NewRouter(d Deps) *http.ServeMux {
	mux := http.NewServeMux()

	// Pages (SSR shells – placeholders for now)
	mux.HandleFunc("/", Home)                    // GET /
	mux.HandleFunc("/artists", ArtistsPage)      // GET /artists
	mux.HandleFunc("/artist/", ArtistDetailPage) // GET /artist/{id}
	mux.HandleFunc("/dates", DatesPage)          // GET /dates
	mux.HandleFunc("/locations", LocationsPage)
	mux.HandleFunc("/relation", RelationPage)

	// JSON API (stubs returning { "ok": true } for now)
	mux.HandleFunc("/api/v1/featured-artists", APIFeaturedArtists)
	mux.HandleFunc("/api/v1/artists", APIArtists)
	mux.HandleFunc("/api/v1/artists/", APIArtistByID) // /api/v1/artists/{id}
	mux.HandleFunc("/api/v1/dates/explore", APIDatesExplore)
	mux.HandleFunc("/api/v1/locations/explore", APILocationsExplore)
	mux.HandleFunc("/api/v1/lookup/artists-by-date", APILookupArtistsByDate)
	mux.HandleFunc("/api/v1/lookup/artists-by-location", APILookupArtistsByLocation)

	// Health
	mux.HandleFunc("/health", health)

	// NotFound: ServeMux will 404 anything unregistered; we’ll render a template later.
	return mux
}
