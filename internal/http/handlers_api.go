package server

import (
	"encoding/json"
	"net/http"
)

func APIFeaturedArtists(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APIArtists(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APIArtistByID(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APIDatesExplore(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APILocationsExplore(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APILookupArtistsByDate(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func APILookupArtistsByLocation(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
