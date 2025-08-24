package server

import (
	"log"
	"net/http"
	"runtime/debug"

	"groupie-tracker/internal/render"
)

func RecoverWithRenderer(r *render.Renderer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Printf("panic: %v\n%s", rec, debug.Stack())
					w.WriteHeader(http.StatusInternalServerError)
					// Best-effort render; fall back to plain text if template fails
					if r != nil && r.Render(w, "error_500", render.PageData{Title: "Server error"}) == nil {
						return
					}
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, req)
		})
	}
}
