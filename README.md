# groupie-tracker
A clean, standard-library Go web app that renders artist/locations UI on the server and exposes a small JSON API tailored for the frontend. Data is fetched live from the public Groupie API, then normalized, cached, and served with predictable shapes for a great DX/UX.

---

## Table of contents

* Features

* Architecture

* Quick start

* Configuration

* Run & develop

* API (quick reference)

* Frontend & theming

* Project layout

* Testing

* Contributing

* Troubleshooting

* License & attributions

---

## Features

* Stdlib-only Go backend with graceful shutdown, logging, panic recovery, and an in-memory TTL cache.

* Server-rendered pages for home, artists, dates, locations, relation; interactive sections hydrate via JSON endpoints.

* Live data from the Groupie API, normalized to stable ISO-8601 dates and consistent labels. 

* Clean API contract with uniform error envelopes and sensible status codes (400/404/502/504). 

* Developer-friendly structure: clear separation between fetch (I/O), service (business logic), http (handlers), render (templates).

---

## Architecture

The app is a small monolith with four layers:

* `internal/fetch` — calls the public Groupie endpoints, validates status codes, and decodes JSON into `internal/domain` types. No normalization here.

* `internal/service` — domain logic: normalization (e.g., date format & location labels), bucketing, insights.

* `internal/http` — router, page handlers (SSR), API handlers, middlewares (logging & recover).

* `internal/render` — parses templates/*.html once and renders named pages. 

Data contract highlights:

* Dates returned by our API are normalized to **ISO**  `YYYY-MM-DD` (e.g., `14-12-1973` → `1973-12-14`), and location slugs get human labels (e.g., `los_angeles-usa` → `Los Angeles, USA`). 

* Errors use a single JSON envelope:
```json
{ "error": { "code": "<CODE>", "message": "Human message" } }
```

---

## Quick start
### Prerequisites

* Go 1.21+ (or any version compatible with your go.mod)

* Internet access (to reach the public Groupie API)

### Clone & run
```json
git clone <this-repo-url>
cd groupie-tracker
go run ./cmd/groupie-tracker
```
The server listens on `http://localhost:8080` by default.

---

## Configuration

Environment variables (all optional):
| Variable          | Default | Description                                               |
| ----------------- | ------- | --------------------------------------------------------- |
| `PORT`            | `8080`  | HTTP listen port                                          |
| `HTTP_TIMEOUT_MS` | `3000`  | Outbound HTTP client timeout (ms)                         |
| `CACHE_TTL_S`     | `300`   | TTL for in-memory cache in seconds (`0` disables caching) |

These govern the outbound client used in internal/fetch and the app’s cache behavior.

---

## Run & develop

* **Dev server:** `go run ./cmd/groupie-tracker`

* **Build:** `go build ./cmd/groupie-tracker`

* **Static files are served under** `/static/*` from the `static/` directory.

* **Templates** live in `templates/` and are parsed at startup; see Frontend & theming
.

### Middlewares

* **Recover** — converts panics to a 500 page without crashing the process.

* **Logging** — request/response summary with duration.

---

## API (quick reference)

Full details are in `docs/api-contract.md`; below are the endpoints you’ll use most often. 

`GET /health` → `{ "status": "ok" }`

`GET /api/v1/featured-artists?limit=12`

`GET /api/v1/artists?query=queen&year_min=1970&size=24&page=1`

`GET /api/v1/artists/{id}`

`GET /api/v1/artists/{id}/relation`

`GET /api/v1/locations/{id}` — normalized points with optional server-side geocoding

`GET /api/v1/dates/explore?group=month&year=2019`

`GET /api/v1/locations/explore?group=country`

`GET /api/v1/lookup/artists-by-date?date=YYYY-MM-DD`

`GET /api/v1/lookup/artists-by-location?city=slug or ?country=slug`

### Status codes:
`200` **O**K · `400` **Bad Request** · `404` **Not Found** · `405` **Method Not Allowed** · `502` **Bad Gateway** · `504` **Timeout**. 

---

## Frontend & theming

Pages are **SSR shells** with progressive enhancement via small JS modules in `static/js`. Visual design follows `docs/STYLEGUIDE.md` (colors, type, gradients) and uses a themed base layout. 

### Error pages
Custom **404** and **500** templates match the site theme and include tasteful motion (CSS-only) while respecting prefers-reduced-motion.

### Style highlights (from Style Guide)

* Palette includes *Accent Dark* #2D3142, *Highlight Purple* #9D4EDD, *Highlight Teal* #00BFA6.

* Headings: *Montserrat*; Body: *Inter*; Link accents follow highlight colors; gradient examples provided. 

### Fonts
The project includes *ANURATI* for hero/eyebrow text. It’s free for personal and commercial use per the font’s author notice. 

---

## Project Layout
```json
.
├── cmd/groupie-tracker           # Entry point (bootstrap wiring)
├── internal/
│   ├── domain/                   # Typed models (mirror upstream)
│   ├── fetch/                    # External HTTP calls to Groupie API
│   ├── http/                     # Router, handlers, middleware
│   ├── platform/                 # Config, http client, cache, server
│   ├── render/                   # Template parsing & rendering
│   └── service/                  # Normalization, aggregation, insights
├── templates/                    # SSR templates (layout + pages)
├── static/                       # CSS/JS/IMG assets
├── docs/                         # API contract, repo guide, style guide
└── testdata/                     # Fixtures (e.g., teasers.json)

26 directories, 97 files
```

See `docs/repo-structure.md` for a guided tour of each folder and how to add new features.

---

## Testing

We favor fast, table-driven unit tests and black-box **HTTP handler tests** using httptest. External HTTP calls are stubbed via a custom http.RoundTripper, and the cache is seeded for determinism.

### Common commands
```json
# run all tests with race detector & shuffled order
go test ./... -race -count=1 -shuffle=on

# coverage summary + HTML report
go test ./... -race -coverprofile=cover.out
go tool cover -func=cover.out
go tool cover -html=cover.out
```

### What’s covered

* **Unit:** date normalization, label helpers, param parsing.

* **HTTP:** routes, 404/405 matrix, recover middleware (panic→500), page guards (e.g., `/locations?artist=`), JSON shape/status.

* **Fetch:** upstream calls fully stubbed (no real network).

### Contributing

We aim for tiny, focused PRs.

**Branching:** feature branches off `main`.

* **Commits:** Conventional Commit style (`feat:`, `fix:`, `test:`…) is appreciated.

* **Style:** run `gofmt`/`go vet`; keep handlers small and push data shaping into `service/`.

* **Tests:** add table-driven cases for new param branches; use httptest for handlers and a fake RoundTripper for fetch.

### Please read:

* `docs/repo-structure.md` (where code belongs) 

* `docs/api-contract.md` (how endpoints should behave) 

* `docs/STYLEGUIDE.md` (UI consistency)

---

## Troubleshooting

* **Blank/odd dates in UI** → ensure normalization is used (ISO `YYYY-MM-DD`), see service helpers and API contract. 

* **Map shows but no pins** → upstream location slugs may lack geocodes; server falls back gracefully (points may omit `lat/lng`).

* **`502` from API** → indicates an upstream Groupie error or non-200; retry later or inspect logs for the failing endpoint. 

* **404 on `/locations?artist=`** → the page guard enforces numeric & known IDs; pick an artist from the sidebar to proceed.

---

## License & attributions

### Fonts: 
* *ANURATI* by Emmeran Richard — free for commercial and personal use (see docs/Please Read This.rtf). 

---

## Maintainership

If you have questions or want to propose a change to the API shapes, open an issue referencing the section in `docs/api-contract.md` that you want to adjust. Consistency and backward compatibility are prioritized. 

## Authors
* *Adeola Olakijena*
* *Romain Maillard*
* *Noble Eluwah*