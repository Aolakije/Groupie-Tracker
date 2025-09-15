package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/fetch"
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

	// --- Guard the optional artist query ---
	q := strings.TrimSpace(r.URL.Query().Get("artist"))
	if q != "" {
		id, err := strconv.Atoi(q)
		if err != nil || id <= 0 {
			h.render404(w, r)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		ok, _ := h.artistExists(ctx, id)
		if !ok {
			h.render404(w, r)
			return
		}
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

func (h *handlers) artistExists(ctx context.Context, id int) (bool, error) {
	artistsAny, err := h.d.Cache.GetOrLoad(ctx, "artists:list", h.d.CacheTTL, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, h.d.Client)
	})
	if err != nil || artistsAny == nil {
		return false, err
	}
	for _, a := range artistsAny.([]domain.Artist) {
		if a.ID == id {
			return true, nil
		}
	}
	return false, nil
}
