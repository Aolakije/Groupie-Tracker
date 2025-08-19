package platform

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment variables:
//
//   PORT               (int)    default 8080, valid 1024–65535
//   HTTP_TIMEOUT_MS    (int)    default 3000 ms, valid 100–30000
//   CACHE_TTL_S        (int)    default 300 s, valid 0–3600
//   MODE               (string) default "live", allowed: "live", "fixtures"
//
// Usage:
//   cfg, err := platform.FromEnv()
//   if err != nil { /* fail fast */ }
//   log.Printf("config: %s", cfg.String())

type Mode string

const (
	ModeLive     Mode = "live"
	ModeFixtures Mode = "fixtures"
)

const (
	defaultPort        = 8080
	defaultHTTPTimeout = 3 * time.Second
	defaultCacheTTL    = 5 * time.Minute
	defaultMode        = ModeLive
	minPort            = 1024
	maxPort            = 65535
	minHTTPTimeoutMS   = 100
	maxHTTPTimeoutMS   = 30000
	maxCacheTTLS       = 3600
)

// Config holds runtime knobs for the server and HTTP client.
type Config struct {
	Port        int           // TCP port the HTTP server listens on
	HTTPTimeout time.Duration // Upstream HTTP timeout (client) in duration
	CacheTTL    time.Duration // In-memory cache TTL for upstream responses
	Mode        Mode          // "live" or "fixtures"
}

// FromEnv builds Config from environment variables, applying defaults and validation.
func FromEnv() (Config, error) {
	cfg := Config{
		Port:        defaultPort,
		HTTPTimeout: defaultHTTPTimeout,
		CacheTTL:    defaultCacheTTL,
		Mode:        defaultMode,
	}

	// PORT
	if v := strings.TrimSpace(os.Getenv("PORT")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("invalid PORT %q: %w", v, err)
		}
		cfg.Port = n
	}

	// HTTP_TIMEOUT_MS
	if v := strings.TrimSpace(os.Getenv("HTTP_TIMEOUT_MS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("invalid HTTP_TIMEOUT_MS %q: %w", v, err)
		}
		cfg.HTTPTimeout = time.Duration(n) * time.Millisecond
	}

	// CACHE_TTL_S
	if v := strings.TrimSpace(os.Getenv("CACHE_TTL_S")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("invalid CACHE_TTL_S %q: %w", v, err)
		}
		cfg.CacheTTL = time.Duration(n) * time.Second
	}

	// MODE
	if v := strings.TrimSpace(os.Getenv("MODE")); v != "" {
		switch strings.ToLower(v) {
		case string(ModeLive):
			cfg.Mode = ModeLive
		case string(ModeFixtures):
			cfg.Mode = ModeFixtures
		default:
			return cfg, fmt.Errorf("invalid MODE %q: must be one of: live, fixtures", v)
		}
	}

	// Validate ranges.
	if cfg.Port < minPort || cfg.Port > maxPort {
		return cfg, fmt.Errorf("invalid PORT %d: must be between %d and %d", cfg.Port, minPort, maxPort)
	}
	if ms := cfg.HTTPTimeout / time.Millisecond; ms < minHTTPTimeoutMS || ms > maxHTTPTimeoutMS {
		return cfg, fmt.Errorf("invalid HTTP_TIMEOUT_MS %d: must be between %d and %d",
			ms, minHTTPTimeoutMS, maxHTTPTimeoutMS)
	}
	if ttl := cfg.CacheTTL / time.Second; ttl < 0 || ttl > maxCacheTTLS {
		return cfg, fmt.Errorf("invalid CACHE_TTL_S %d: must be between %d and %d (0 disables caching)",
			ttl, 0, maxCacheTTLS)
	}

	return cfg, nil
}

// String returns a concise, human-readable summary for logs.
func (c Config) String() string {
	return fmt.Sprintf("mode=%s port=:%d http_timeout=%s cache_ttl=%s",
		c.Mode, c.Port, c.HTTPTimeout, c.CacheTTL)
}

// Addr returns the server address in :port form.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}
