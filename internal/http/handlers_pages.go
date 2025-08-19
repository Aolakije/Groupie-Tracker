package server

import (
	"net/http"

	"groupie-tracker/internal/render"
)

func (h *handlers) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	_ = h.d.Renderer.Render(w, "home", render.PageData{
		Title: "Home",
	})
}

func (h *handlers) ArtistsPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Artists OK")) // will template later
}

func (h *handlers) ArtistDetailPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Artist Detail OK")) // will template later
}

func (h *handlers) DatesPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Dates OK"))
}

func (h *handlers) LocationsPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Locations OK"))
}

func (h *handlers) RelationPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Relation OK"))
}
