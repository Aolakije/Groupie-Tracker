package server

import (
	"encoding/json"
	"net/http"
)

func (h *handlers) APIFeaturedArtists(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func (h *handlers) APIArtists(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
}

func (h *handlers) APIArtistByID(w http.ResponseWriter, r *http.Request) {
	writeOK(w)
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

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
