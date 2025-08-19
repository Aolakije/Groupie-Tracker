# Groupie Tracker – Internal API Contract (v1)

This document defines the **backend–frontend contract** for our monolithic Go app (stdlib only). It assumes **Live Mode** (we call the public Groupie endpoints directly) and augments/normalises data for a stable, UX-friendly shape.

## 1. Overview

- **Primary goal:** Serve clean JSON tailored to our UI while sourcing live data from:
  - `https://groupietrackers.herokuapp.com/api/artists`
  - `https://groupietrackers.herokuapp.com/api/locations/{id}`
  - `https://groupietrackers.herokuapp.com/api/dates/{id}`
  - `https://groupietrackers.herokuapp.com/api/relation/{id}`
- **Teasers DB:** We maintain our own small table for hero “teaser” data keyed by `artist_id`. In **Live Mode**, we enrich artist info by joining public data with our teaser records.
- **Server-side rendering (SSR):** Pages are rendered on the server; interactive sections request JSON from the endpoints below.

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
