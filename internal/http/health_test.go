package server

import (
	"net/http/httptest"
	"testing"
)

func TestHealthOK(t *testing.T) {
	h := &handlers{} // deps not needed for health
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h.health(w, req)

	res := w.Result()
	if res.StatusCode != 200 {
		t.Fatalf("status = %d; want 200", res.StatusCode)
	}
	ct := res.Header.Get("Content-Type")
	if ct == "" {
		t.Fatalf("missing Content-Type")
	}
}
