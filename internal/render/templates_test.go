package render

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestRenderer_LoadsAndRendersPages(t *testing.T) {
	dir := filepath.Join("..", "..", "templates") // internal/render → ../../templates
	r, err := New(dir)
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}

	// Render a couple of pages to ensure the set is sane.
	rr := httptest.NewRecorder()
	if err := r.Render(rr, "artists", PageData{Title: "Artists"}); err != nil {
		t.Fatalf("render artists: %v", err)
	}
	if rr.Body.Len() == 0 {
		t.Errorf("render artists wrote empty body")
	}

	rr = httptest.NewRecorder()
	if err := r.Render(rr, "error_404", PageData{Title: "Not Found"}); err != nil {
		t.Fatalf("render 404: %v", err)
	}
	if rr.Body.Len() == 0 {
		t.Errorf("render 404 wrote empty body")
	}
}
