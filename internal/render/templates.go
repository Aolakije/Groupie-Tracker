package render

import (
	"html/template"
	"net/http"
	"path/filepath"
)

type Renderer struct {
	t *template.Template
}

type PageData struct {
	Title string
	Data  any
}

// New parses all .html files in the given directory once at startup.
func New(dir string) (*Renderer, error) {
	pattern := filepath.Join(dir, "*.html")
	t, err := template.ParseGlob(pattern)
	if err != nil {
		return nil, err
	}
	return &Renderer{t: t}, nil
}

// Render executes a named template (e.g., "home") with the given data.
func (r *Renderer) Render(w http.ResponseWriter, name string, data PageData) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return r.t.ExecuteTemplate(w, name, data)
}
