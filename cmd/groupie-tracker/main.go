package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	server "groupie-tracker/internal/http"
	"groupie-tracker/internal/platform"
)

func main() {
	// 1) Config
	cfg, err := platform.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("config: %s", cfg.String())

	// 2) Outbound HTTP client with timeout
	client := platform.NewHTTPClient(cfg.HTTPTimeout)

	// 3) Router (all routes registered as stubs for now)
	mux := server.NewRouter(server.Deps{
		Client: client,
	})

	// 4) Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 5) Middlewares (recover → logging → mux)
	handler := server.Recover(server.Logging(mux))

	// 6) HTTP server + graceful shutdown
	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for Ctrl+C / SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("server stopped")
}
