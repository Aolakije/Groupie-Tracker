# Groupie Tracker — Repository Guide

This document orients new contributors to the codebase: what each folder/file does today, what lives where, and where future features should go.

TL;DR: It’s a monolithic Go app (stdlib only) with a thin HTTP layer, a fetch layer for the public Groupie API, a service layer for normalisation/aggregation, and server-rendered templates for pages.

---

## Quick Start
### Build/run (dev):
```bash
go run ./cmd/groupie-tracker
```
### Config via env (see .env.example):
- PORT (default 8080)

- HTTP_TIMEOUT_MS (default 3000)

- CACHE_TTL_S (default 300)

- MODE = live | fixtures (we use live)

---

## Directory map (what to find where)
```bash
noble@Noble:~/Zone01/groupie-tracker$ tree .
.
├── README.md
├── cmd
│   └── groupie-tracker             # Binary entrypoint
│       └── main.go                 # Wires config → http.Client → router → server (graceful shutdown)
├── docs
│   ├── repo-structure.md           # (This file) Repository explainer
│   ├── STYLEGUIDE.md               # Code & UX conventions for this repo
│   └── api-contract.md             # Backend–frontend JSON contracts & query params
├── go.mod
├── internal
│   ├── domain                      # Strongly-typed data models (mirror upstream payloads)
│   │   └── models.go
│   ├── fetch                       # Live HTTP calls to the public Groupie API
│   │   ├── artists.go              # GetArtists(ctx, client) → []domain.Artist
│   │   ├── base.go                 # Base URL helpers, URL join/query helpers
│   │   ├── dates.go                # GetArtistDates(ctx, client, id)
│   │   ├── locations.go            # GetArtistLocations(ctx, client, id)
│   │   └── relations.go            # (planned) GetArtistRelation(ctx, client, id)
│   ├── http                        # Web layer: router, handlers, middleware
│   │   ├── handlers_api.go         # /api/v1/* JSON endpoints (live; some stubs)
│   │   ├── handlers_health.go      # /health
│   │   ├── handlers_pages.go       # SSR page handlers (currently lightweight)
│   │   ├── middleware_logging.go   # Request logging (method, path, status, duration)
│   │   ├── middleware_recover.go   # Panic-safety (returns 500; server stays up)
│   │   └── router.go               # Registers all routes; injects dependencies
│   ├── platform                    # Cross-cutting: config, http client, server
│   │   ├── config.go               # FromEnv(): validates env; holds Config
│   │   ├── httpclient.go           # NewHTTPClient(timeout): tuned transport
│   │   └── server.go               # NewHTTPServer(): sensible timeouts
│   ├── render                      # Template parsing/rendering
│   │   └── templates.go            # ParseGlob at startup; Render(name, data)
│   └── service                     # Business logic: normalisers & aggregations # (planned) date & location normalisers
├── static                          # Public assets served at /static/*
│   ├── css
│   │   └── styles.css
│   ├── img
│   └── js
│       └── app.js
├── templates                       # SSR templates (frontend-owned)
│   ├── 404.html                    # Not found
│   ├── 500.html                    # Internal server error
│   ├── home.html                   # Home page
│   └── layout.html                 # Base layout (head, nav, footer)
├── testdata
│   └── teasers.json                # Local teaser DB (hero section)
└── tools
```

---

## Layer responsibilities (and where new code should go)
### `cmd/groupie-tracker/`

- **What it does:** Start-up/bootstrap only.

- **Keep it thin:** Read config, create the outbound HTTP client, parse templates, build the router, wrap middlewares, start server, graceful shutdown.

- **Future additions:** None; avoid putting app logic here.

### `internal/platform/`

- **Config (config.go):** Loads env; applies defaults; validates ranges; logs concise summary (Config.String()).

- **HTTP client (httpclient.go):** Centralised client/transport with timeouts; re-use across fetch calls.

- **Server (server.go):** Common server settings (read header timeout, idle timeout).

- **Future additions:** `cache.go` (in-memory TTL cache with mutex/singleflight) if we introduce caching.

`internal/domain/`

- **Purpose:** Strongly typed Go structs for upstream payloads and core app entities.

- **Current:** Artist, ArtistDates, ArtistLocations, ArtistRelation.

- **Future:** Add internal DTOs if you need different shapes for API responses (e.g., bucketed results, highlights). Keep “upstream mirrors” and “our DTOs” separate to avoid confusion.

### `internal/fetch/`

- **Purpose:** The only place that talks to external HTTP (the Groupie API).

- **Current:** GetArtists.

- **Planned:**

    - `GetArtistDates(ctx, client, id)`

    - `GetArtistLocations(ctx, client, id)`

    - `GetArtistRelation(ctx, client, id)`

**Rules of thumb:**

- Always accept context.Context (propagate request deadlines).

- Validate HTTP status; return rich errors (which endpoint failed).

- Decode JSON here, return typed domain.* values.

- No normalisation here—keep fetch pure.

### `internal/service/`

- **Purpose:** Business logic: normalisation, aggregation, and composition of multiple fetches.

- **Planned now:**

    - **Normalisers:**

        - `NormalizeDate(dd-mm-yyyy)` → `yyyy-mm-dd` (strip leading *)

        - `LocationLabel("los_angeles-usa")` → `"Los Angeles, USA"`

    - **Highlights (Phase 4):** given one artist’s dates/locations/relation, compute:

member count, career length, first/last show, cities & countries played, busiest year, top city.

**Later:** Bucketing for `/api/v1/dates/explore` and `/api/v1/locations/explore`.

### `internal/http/`

- **router.go:** Creates `*http.ServeMux`, registers all routes, and keeps dependencies in one Deps struct (e.g., Client, Renderer).

- **`handlers_pages.go`:** SSR pages (right now minimal). Use render.Renderer to render templates.

- **`handlers_api.go`:** JSON endpoints. Do all parameter reading/validation here, then call service and/or fetch.

- **`handlers_health.go`:** `/health` returns simple OK JSON.

- **`middleware_logging.go` / `middleware_recover.go`:** Request logging + panic safety.

**Adding new endpoints (pattern):**

1. Add a method on *handlers in handlers_api.go (e.g., APIDatesExplore).

2. Register it in router.go.

3. Parse/validate query params in the handler and call a service function.

4. Return JSON with a uniform error envelope when needed:
```json
{ "error": { "code": "BAD_REQUEST", "message": "..." } }
```

### `internal/render/`

- **`templates.go`:** Parses `templates/*.html` once at startup. `Renderer.Render(w, "name", PageData)` renders a named template.

- **Guideline:** Rendering only; no data shaping here.

### `templates/`

- **Owned by frontend teammate(s).** You’ve provided a minimal base (layout.html) and placeholders.

- **Names/blocks:** We’re using named templates (layout, home, etc.). Frontend can extend/replace without touching Go.

### `static/`

- Plain assets exposed at `/static/*` via `http.FileServer`.

### `testdata/`

- **Optional fixtures.** We’re targeting live mode; this is available if you need offline demos or tiny golden tests.

- **teasers.json:** optional “hero” metadata (teaser text, tags, priority) keyed by artist_id.

---

## HTTP surface (current & planned)

### Pages (SSR)

- `GET /` — home (no API dependency)

- `GET /artists` — list shell (later: consumes `/api/v1/artists` via SSR or client side)

- `GET /artist/{id}` — detail shell (later: insights panel triggers an event)

- `GET /dates` — shell

- `GET /locations` — shell

- `GET /relation` — shell

### JSON API (backend–frontend contract; live)

- `GET /api/v1/artists` — list, supports ?query= (more filters to add: year_min, year_max, members, page, size)

- `GET /api/v1/artists/{id}` — one artist (later: include highlights)

- `GET /api/v1/artists/{id}/relation` — city→dates map (ISO dates) (to be registered if not yet)

- `GET /api/v1/featured-artists` — join live /artists with local teasers (limit 12)

- `GET /api/v1/dates/explore` — planned bucketed by year|month|day (returns artists per bucket)

- `GET /api/v1/locations/explore` — planned grouped by country|city (returns artists per bucket)

- `GET /api/v1/lookup/artists-by-date` — planned quick reverse lookup

- `GET /api/v1/lookup/artists-by-location` — planned quick reverse lookup

### Ops

- `GET /health` — readiness/liveness
---

## Typical request lifecycle (JSON endpoint)

1. **Router** matches, creates handlers receiver.

2. **Handler (internal/http/handlers_api.go)**

- Validates query/path params.

- Creates context with timeout.

- Calls service (preferred) or fetch (if simple).

3. **Service (internal/service/…)**

- Calls fetch to load upstream data as needed.

- Normalises/aggregates into our response DTO.

4. **Handler** writes JSON with consistent headers and error envelope.

5. **Logging middleware** records method, path, status, bytes, duration.

6. **Recover middleware** protects from panics (500 page/JSON).

---

## How to add a new feature (worked examples)
1) **Add `/api/v1/dates/explore`**

- **`service/`:**

    - Write `BuildDateBuckets(ctx, client, filters)` that:

        - loads all artists (or iterate by artist), fetches dates/{id},

        - normalises dates to ISO,

        - builds buckets (`YYYY`, `YYYY-MM`, `YYYY-MM-DD`) → unique artists per bucket.

- **`http/handlers_api.go`:**

    - Implement APIDatesExplore:

        - Parse `from/to` or `year/month`; parse group with default month.

        - Call `BuildDateBuckets`, return the buckets array and echo filters.

- **`router.go`:** register the handler.

2) **Add artist highlights to `/api/v1/artists/{id}`**

- **`service/`:**

    - `BuildArtistHighlights(ctx, client, id)`:

        - fetch `relation/locations/dates` for that artist,

        - compute `first/last show`, busiest year, cities & countries counts, top city.

- **`http/handlers_api.go`:**

    - In `APIArtistByID`, after fetching the artist, call BuildArtistHighlights and extend the response with `"highlights": {...}`.

---

 ## Error handling & status codes

- **200 success.**

- **400 `BAD_REQUEST`** — invalid/missing params (e.g., month=13, non-int id).

- **404 `NOT_FOUND`** — unknown route or artist ID not present upstream.

- **502/503 upstream issues:**

    - `UPSTREAM_BAD_RESPONSE` (unexpected JSON/shape),

    - `UPSTREAM_TIMEOUT` (context deadline exceeded).

- **`500 INTERNAL`** — unexpected server error (panic recovered).

All JSON errors use:
```json
{ "error": { "code": "<CODE>", "message": "<human message>" } }
```

---

## Testing (lightweight plan)

- **Unit (service):**

    - Date normaliser: `"*23-08-2019"` → `"2019-08-23"`, invalid handling.

    - Location label: `"los_angeles-usa"` → `"Los Angeles, USA"`.

- **Integration (http):**

    - `httptest` server; call `/api/v1/artists` and assert shape.

    - Simulate upstream failures (use context timeouts or a fake client) and assert error envelopes.

---

## Roadmap / where future functions will live

- **Caching** (`internal/platform/cache.go`): TTL cache for `/artists` and per-artist bundles.

- **Explore endpoints** (`internal/service/buckets.go`): date/location bucketing logic.

- **Insights event** (`internal/service/insights.go`): goroutines/channels to compute highlights asynchronously upon a UI action.

- **Template pages** (`templates/*.html`): frontend will replace current placeholders with the production UI (hero slider, explore cards).

- **SSR data** (optional): if you render some data on the server, add small view-model builders in `service/` and call them from page handlers.

---

## Conventions & style

- **Stdlib only** (project requirement).

- **Contexts:** every outbound call takes the request context with an enforced timeout.

- **No logic in templates** beyond simple presentation.

- **Small handlers:** parameter parsing + calls into service.

- **Pure fetch:** no normalisation in fetch.

- **Clear commits:** Conventional Commit style; small PRs linked to issues.

---

Welcome aboard! If you’re adding a new route or feature and you’re unsure where it belongs, default to:

- **fetch** for external I/O,

- **service** for data shaping,

- **http** for request/response and validation,

- **domain** for types,

- **render/templates** for SSR views.