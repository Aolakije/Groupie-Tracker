package render

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

type Renderer struct {
	views map[string]*template.Template // key: view name (e.g., "homepage", "artists")
}

type PageData struct {
	Title string
	Data  any
}

// New builds one template set per page: [layout.html + page.html].
// Key = filename without extension (e.g., "homepage", "artists", "404", "500").
// Also adds convenient aliases for error pages ("error_404", "error_500").
func New(dir string) (*Renderer, error) {
	layout := filepath.Join(dir, "layout.html")

	pages, err := filepath.Glob(filepath.Join(dir, "*.html"))
	if err != nil {
		return nil, err
	}

	views := make(map[string]*template.Template)
	for _, page := range pages {
		base := filepath.Base(page)
		if base == "layout.html" {
			continue
		}

		// Parse layout + this page together, so blocks (content/head_extra) bind to this page only.
		t, err := template.ParseFiles(layout, page)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", base, err)
		}

		key := strings.TrimSuffix(base, filepath.Ext(base)) // e.g., homepage, artists, 404, 500
		views[key] = t

		// Friendly aliases for error pages if your handlers use these names
		if key == "404" {
			views["error_404"] = t
		}
		if key == "500" {
			views["error_500"] = t
		}
	}

	return &Renderer{views: views}, nil
}

// Render selects the template set by name (view key) and executes "layout".
// Example: Render(w, "homepage", data) will use [layout + homepage.html].
func (r *Renderer) Render(w http.ResponseWriter, view string, data PageData) error {
	t, ok := r.views[view]
	if !ok {
		http.Error(w, "template not found: "+view, http.StatusInternalServerError)
		return fmt.Errorf("template not found: %s", view)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Always execute the base layout; per-page blocks are already in this set.
	return t.ExecuteTemplate(w, "layout", data)
}
