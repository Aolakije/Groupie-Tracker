package server

import (
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/internal/render"
)

func (h *handlers) Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		h.render404(w, r)
		return
	}
	_ = h.d.Renderer.Render(w, "homepage", render.PageData{
		Title: "Home",
	})
}

func (h *handlers) SlidesPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.d.Renderer.Render(w, "slides", render.PageData{
		Title: "Explore"}); err != nil {
		h.render404(w, r)
		return
	}
}

func (h *handlers) ArtistsPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = h.d.Renderer.Render(w, "artists", render.PageData{
		Title: "Artists",
	})
}

func (h *handlers) ArtistDetailPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// path: /artist/{id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		h.render404(w, r)
		return
	}
	if _, err := strconv.Atoi(parts[1]); err != nil {
		h.render404(w, r)
		return
	}
	_ = h.d.Renderer.Render(w, "artist_detail", render.PageData{
		Title: "Artist",
		Data:  map[string]any{"id": parts[1]},
	})
}

func (h *handlers) DatesPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = h.d.Renderer.Render(w, "dates", render.PageData{Title: "Dates"})
}

func (h *handlers) LocationsPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = h.d.Renderer.Render(w, "locations", render.PageData{Title: "Locations"})
}

func (h *handlers) RelationPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = h.d.Renderer.Render(w, "relation", render.PageData{Title: "Relation"})
}

// --- helpers ---

func (h *handlers) render404(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	_ = h.d.Renderer.Render(w, "error_404", render.PageData{
		Title: "Not Found",
		Data:  map[string]any{"path": r.URL.Path},
	})
}
