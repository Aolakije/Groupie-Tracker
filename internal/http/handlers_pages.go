package server

import (
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Home OK")) // will render template later
}

func ArtistsPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Artists OK"))
}

func ArtistDetailPage(w http.ResponseWriter, r *http.Request) {
	// NOTE: path format /artist/{id}; we’ll parse the id later.
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Artist Detail OK"))
}

func DatesPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Dates OK"))
}

func LocationsPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Locations OK"))
}

func RelationPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Relation OK"))
}
