# Groupie Tracker – Internal API Contract (v1)

This document defines the **backend–frontend contract** for our monolithic Go app (stdlib only). It assumes **Live Mode** (we call the public Groupie endpoints directly) and augments/normalises data for a stable, UX-friendly shape.

---

## 1. Overview

- **Primary goal:** Serve clean JSON tailored to our UI while sourcing live data from:
  - `https://groupietrackers.herokuapp.com/api/artists`
  - `https://groupietrackers.herokuapp.com/api/locations/{id}`
  - `https://groupietrackers.herokuapp.com/api/dates/{id}`
  - `https://groupietrackers.herokuapp.com/api/relation/{id}`
- **Teasers DB:** We maintain our own small table for hero “teaser” data keyed by `artist_id`. In **Live Mode**, we enrich artist info by joining public data with our teaser records.
- **Server-side rendering (SSR):** Pages are rendered on the server; interactive sections request JSON from the endpoints below.

---

## Base URL: **`http://localhost:<PORT>` (default `:8080`)**  
## Auth: **none**  
## Content-Type: **`application/json; charset=utf-8`**

---

## 2. Conventions

- **Dates:** All dates we return are **ISO-8601** strings `YYYY-MM-DD` (we normalise public data like `14-12-1973` → `1973-12-14` and strip leading `*` if present).
- **Locations:** Public API often provides `city-country` slugs (e.g., `los_angeles-usa`). We return both:
  - `label` (e.g., `Los Angeles, USA`)
  - `slug` (e.g., `los_angeles-usa`)
- **Images:** Always absolute URLs (we pass through the public image URL).
- **Pagination:** `page` (1-based), `size` (default 24, max 60). Responses include `page`, `size`, `total`.
- **Errors (uniform envelope):**
  ```json
  {
    "error": { "code": "UPSTREAM_TIMEOUT", "message": "Data temporarily unavailable" }
  }

---

## Status codes

- **200** OK success

- **400** BAD_REQUEST bad or missing params

- **404** NOT_FOUND resource not found

- **405** METHOD_NOT_ALLOWED wrong HTTP method

- **502** BAD_GATEWAY upstream API failure

- **504** GATEWAY_TIMEOUT timed out while computing insights

## Caching (server-side)

- **In-memory TTL cache**: artists:list, teasers:list, artist:{id}:{relation|dates|locations}

- **TTL controlled by env** CACHE_TTL_S (0 disables)

---

## CORS

- **Not enabled by default**; not required when FE is same-origin.

---

## Health
**`GET /health`**

Simple liveness.

**200**
```json
{ "status": "ok" }
```

---

## Featured
**`GET /api/v1/featured-artists?limit=12`**

Joins live `/artists` with public teasers hosted on GitHub Pages by `id`.

### Query

- **`limit`** (int, 1–24, default 12)

**200**
```json
{
  "items": [
    {
      "id": 1,
      "name": "Queen",
      "image": "https://…",            // teaser image preferred, fallback to upstream
      "highlight": {
        "member_count": 7,
        "creation_year": 1970,
        "first_album": "1973-12-14",   // ISO
        "teaser": "British rock icons…",
        "genres": ["rock","glam rock"],
        "top_songs": ["Bohemian Rhapsody", "…"]
      }
    }
  ],
  "updated_at": "2025-08-24T10:00:00Z"
}
```
Errors: `400` invalid `limit`, `502` join sources failed.

---

## Artists
**`GET /api/v1/artists`**

List with filters & pagination.

### Query

- **`query`** (st ring; case-insensitive name contains)

- **`year_min`** (int)

- **`year_max`** (int)

- **`members`** (int; exact member count)

- **`page`** (int; default 1)

- **`size`** (int; default 24, max 60)

**200**
```json
{
  "page": 1,
  "size": 24,
  "total": 52,
  "items": [
    {
      "id": 1,
      "name": "Queen",
      "image": "https://…",
      "creation_year": 1970,
      "member_count": 7
    }
  ]
}
```
Errors: `502` upstream artists failure.

**`GET /api/v1/artists/{id}`**

Artist detail (no fan-out).

**`200`**
```json
{
  "id": 1,
  "name": "Queen",
  "image": "https://…",
  "members": ["Freddie Mercury", "Brian May", "…"],
  "creation_year": 1970,
  "first_album_raw": "14-12-1973",
  "first_album_iso": "1973-12-14",
  "locations_url": "https://…/locations/1",
  "concert_dates_url": "https://…/dates/1",
  "relations_url": "https://…/relation/1"
}
```
Errors: `404` unknown id, `502` upstream failure.

---

## Artist relation
**`GET /api/v1/artists/{id}/relation`**

Dates-by-city mapping normalized.

**`200`**
```json
{
  "id": 1,
  "name": "Queen",
  "mapping": [
    { "city": "Los Angeles, USA", "slug": "los_angeles-usa", "dates": ["2019-08-20"] }
  ]
}
```
Cities sorted by number of shows (desc) then A→Z. Dates sorted newest→oldest.
**Errors**: `404`, `502`.

---

## Artist insights (event/action – async)
**`GET /api/v1/artists/{id}/insights`**

Triggers an async job (goroutines + channels) that fans out to relation/dates/locations, aggregates, and returns highlights.

**200**
```json
{
  "id": 1,
  "name": "Queen",
  "member_count": 7,
  "career_length_years": 55,
  "first_show": "2019-01-26",
  "last_show": "2020-02-10",
  "cities_played": 8,
  "countries_played": 3,
  "busiest_year": "2019",
  "top_city": { "slug": "los_angeles-usa", "label": "Los Angeles, USA", "shows": 1 },
  "generated_at": "2025-08-24T10:00:00Z"
}
```
**Errors**: `502` (upstream), `504` (timeout), `404`.

---

## Dates explore
**`GET /api/v1/dates/explore`**

Buckets artists by date.

### Query

- **Range**: `from=YYYY-MM-DD&to=YYYY-MM-DD` or

- **Period**: `year=YYYY [& month=MM]`

- **`group=year|month|day`** (default `month`)

**`200`**
```json
{
  "filters": { "from": "2019-01-01", "to": "2019-12-31", "group": "month" },
  "buckets": [
    {
      "key": "2019-08",
      "label": "August 2019",
      "count_events": 12,
      "artists": [ { "id": 1, "name": "Queen", "image": "https://…" } ]
    }
  ],
  "updated_at": "2025-08-24T10:00:00Z"
}
```
**Errors**: `400` invalid range/params, `502` upstream.

---

## Locations explore
**`GET /api/v1/locations/explore`**

Aggregates artists by country or city.

### Query

- **`group=country|city`** (default country)

- **`country=<slug>`** (optional filter)

- **`city=<slug>`** (optional filter)

**200**
```json
{
  "buckets": [
    {
      "key": "usa",
      "label": "USA",
      "cities_count": 5,
      "artists": [ { "id": 1, "name": "Queen", "image": "https://…" } ]
    }
  ],
  "updated_at": "2025-08-24T10:00:00Z"
}
```
**Errors**: `400` invalid group/filters, `502` upstream.

---

## Lookups
**`GET /api/v1/lookup/artists-by-date?date=YYYY-MM-DD`**

Artists who played on a given day.

**200**
```json
{
  "date": "2019-08-20",
  "count": 3,
  "items": [ { "id": 1, "name": "Queen", "image": "https://…" } ],
  "updated_at": "2025-08-24T10:00:00Z"
}
```

**`GET /api/v1/lookup/artists-by-location?city=slug` or `?country=slug`**

Artists who played in a city or country.

**200**
```json
{
  "country": "uk",
  "country_label": "UK",
  "count": 10,
  "items": [ { "id": 7, "name": "Foo Fighters", "image": "https://…" } ],
  "updated_at": "2025-08-24T10:00:00Z"
}
```
---

## Environment knobs (env)

**`PORT`** (default 8080, valid 1024–65535)

**`HTTP_TIMEOUT_MS`** (default 3000)

**`CACHE_TTL_S`** (default 300, 0 disables caching)

**`MODE`** (live or fixtures; currently using live)