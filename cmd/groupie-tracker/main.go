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
	"groupie-tracker/internal/render"
	"groupie-tracker/internal/service"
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

	// 3) parse templates once at startup (fail fast if broken)
	rndr, err := render.New("templates")
	if err != nil {
		log.Fatalf("template parse error: %v", err)
	}

	// 4) create and pass cache
	cache := platform.NewCache(cfg.CacheTTL > 0)

	// 5) Insights engine: queue size 64, 4 workers (tweak as you like)
	ins := service.NewInsightsEngine(client, cache, cfg.CacheTTL, 64, 4)
	ins.Start(4)

	// 6) Router (all routes registered as stubs for now)
	mux := server.NewRouter(server.Deps{
		Client:   client,
		Renderer: rndr,
		Cache:    cache,
		CacheTTL: cfg.CacheTTL,
		Insights: ins,
	})

	// 7) Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// 8) Middlewares (recover → logging → mux)
	handler := server.RecoverWithRenderer(rndr)(server.Logging(mux))

	// 9) HTTP server + graceful shutdown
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
	ins.Close() // stop engine

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("server stopped")
}
