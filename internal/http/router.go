package server

import (
	"encoding/json"
	"net/http"
)

// Deps wires external dependencies into the router (expand later as needed).
type Deps struct {
	Client *http.Client
}

// NewRouter registers all routes (stub handlers for now).
func NewRouter(d Deps) *http.ServeMux {
	mux := http.NewServeMux()

	// Pages (SSR shells – placeholders for now)
	mux.HandleFunc("/", homeHandler)              // GET /
	mux.HandleFunc("/artists", okPage("Artists")) // GET /artists
	mux.HandleFunc("/artist/", okPage("Artist"))  // GET /artist/{id}
	mux.HandleFunc("/dates", okPage("Dates"))     // GET /dates
	mux.HandleFunc("/locations", okPage("Locations"))
	mux.HandleFunc("/relation", okPage("Relation"))

	// JSON API (stubs returning { "ok": true } for now)
	mux.HandleFunc("/api/v1/featured-artists", okJSON)
	mux.HandleFunc("/api/v1/artists", okJSON)
	mux.HandleFunc("/api/v1/artists/", okJSON) // /api/v1/artists/{id}
	mux.HandleFunc("/api/v1/dates/explore", okJSON)
	mux.HandleFunc("/api/v1/locations/explore", okJSON)
	mux.HandleFunc("/api/v1/lookup/artists-by-date", okJSON)
	mux.HandleFunc("/api/v1/lookup/artists-by-location", okJSON)

	// Health
	mux.HandleFunc("/health", health)

	// NotFound: ServeMux will 404 anything unregistered; we’ll render a template later.
	return mux
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Home OK")) // will render template later
}

func okPage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(name + " OK")) // template later
	}
}

func okJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
