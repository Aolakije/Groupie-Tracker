package service

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"groupie-tracker/internal/domain"
	"groupie-tracker/internal/fetch"
	"groupie-tracker/internal/platform"
)

// ---------- Public API ----------

type Insights struct {
	ID                int      `json:"id"`
	Name              string   `json:"name"`
	MemberCount       int      `json:"member_count"`
	CareerLengthYears int      `json:"career_length_years"`
	FirstShow         string   `json:"first_show,omitempty"` // ISO
	LastShow          string   `json:"last_show,omitempty"`  // ISO
	CitiesPlayed      int      `json:"cities_played"`
	CountriesPlayed   int      `json:"countries_played"`
	BusiestYear       string   `json:"busiest_year,omitempty"`
	TopCity           *TopCity `json:"top_city,omitempty"`
	GeneratedAt       string   `json:"generated_at"`
}

type TopCity struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Shows int    `json:"shows"`
}

// Job & Result allow async queueing/collection via channels.
type Job struct {
	ReqID    string
	ArtistID int
	Ctx      context.Context
	Resp     chan Result
}

type Result struct {
	Data Insights
	Err  error
}

// InsightsEngine is a small worker pool that processes jobs asynchronously.
type InsightsEngine struct {
	jobs   chan Job
	client *http.Client
	cache  *platform.Cache
	ttl    time.Duration
	quit   chan struct{}
}

// NewInsightsEngine creates an engine with a bounded queue and the given worker count.
// queueSize is the number of pending jobs allowed (e.g., 64). workers>=1.
func NewInsightsEngine(client *http.Client, cache *platform.Cache, ttl time.Duration, queueSize, workers int) *InsightsEngine {
	if workers < 1 {
		workers = 1
	}
	return &InsightsEngine{
		jobs:   make(chan Job, queueSize),
		client: client,
		cache:  cache,
		ttl:    ttl,
		quit:   make(chan struct{}),
	}
}

// Start launches the workers. Call once at startup.
func (e *InsightsEngine) Start(workers int) {
	if workers < 1 {
		workers = 1
	}
	for i := 0; i < workers; i++ {
		go e.worker()
	}
}

// Close stops accepting jobs and lets workers drain.
func (e *InsightsEngine) Close() {
	close(e.quit)
	close(e.jobs)
}

// Submit enqueues a job. Returns false if the queue is full.
func (e *InsightsEngine) Submit(j Job) bool {
	select {
	case e.jobs <- j:
		return true
	default:
		return false
	}
}

// ---------- Worker & processing ----------

func (e *InsightsEngine) worker() {
	for {
		select {
		case <-e.quit:
			return
		case job, ok := <-e.jobs:
			if !ok {
				return
			}
			res := e.process(job.Ctx, job.ArtistID)
			// best effort: do not block forever if client is gone
			select {
			case job.Resp <- res:
			case <-job.Ctx.Done():
			}
		}
	}
}

func (e *InsightsEngine) process(ctx context.Context, artistID int) Result {
	now := time.Now().UTC()

	// 1) Get base artist (from cached list)
	artistsAny, err := e.cache.GetOrLoad(ctx, "artists:list", e.ttl, func(ctx context.Context) (any, error) {
		return fetch.GetArtists(ctx, e.client)
	})
	if err != nil {
		return Result{Err: fmt.Errorf("artists list: %w", err)}
	}
	artists := artistsAny.([]domain.Artist)

	var a *domain.Artist
	for i := range artists {
		if artists[i].ID == artistID {
			a = &artists[i]
			break
		}
	}
	if a == nil {
		return Result{Err: fmt.Errorf("artist %d not found", artistID)}
	}

	// 2) Fan-out: relation, dates, locations in parallel (via cache)
	type relRes struct {
		val domain.ArtistRelation
		err error
	}
	type datesRes struct {
		val domain.ArtistDates
		err error
	}
	type locRes struct {
		val domain.ArtistLocations
		err error
	}

	relCh := make(chan relRes, 1)
	datCh := make(chan datesRes, 1)
	locCh := make(chan locRes, 1)

	go func() {
		key := fmt.Sprintf("artist:%d:relation", artistID)
		v, err := e.cache.GetOrLoad(ctx, key, e.ttl, func(ctx context.Context) (any, error) {
			return fetch.GetArtistRelation(ctx, e.client, artistID)
		})
		if err != nil {
			relCh <- relRes{err: err}
			return
		}
		relCh <- relRes{val: v.(domain.ArtistRelation)}
	}()

	go func() {
		key := fmt.Sprintf("artist:%d:dates", artistID)
		v, err := e.cache.GetOrLoad(ctx, key, e.ttl, func(ctx context.Context) (any, error) {
			return fetch.GetArtistDates(ctx, e.client, artistID)
		})
		if err != nil {
			datCh <- datesRes{err: err}
			return
		}
		datCh <- datesRes{val: v.(domain.ArtistDates)}
	}()

	go func() {
		key := fmt.Sprintf("artist:%d:locations", artistID)
		v, err := e.cache.GetOrLoad(ctx, key, e.ttl, func(ctx context.Context) (any, error) {
			return fetch.GetArtistLocations(ctx, e.client, artistID)
		})
		if err != nil {
			locCh <- locRes{err: err}
			return
		}
		locCh <- locRes{val: v.(domain.ArtistLocations)}
	}()

	var (
		rel domain.ArtistRelation
		dat domain.ArtistDates
		loc domain.ArtistLocations
	)
	// collect with context awareness
	collected := 0
	for collected < 3 {
		select {
		case rr := <-relCh:
			if rr.err == nil {
				rel = rr.val
			}
			collected++
		case dr := <-datCh:
			if dr.err == nil {
				dat = dr.val
			}
			collected++
		case lr := <-locCh:
			if lr.err == nil {
				loc = lr.val
			}
			collected++
		case <-ctx.Done():
			return Result{Err: ctx.Err()}
		}
	}

	// 3) Aggregate highlights
	memberCount := len(a.Members)
	careerYears := now.Year() - a.CreationDate
	if careerYears < 0 {
		careerYears = 0
	}

	// Gather all show dates from relation first (richer), fallback to dates list
	allISO := make([]string, 0, 64)
	if len(rel.DatesLocations) > 0 {
		for _, dd := range rel.DatesLocations {
			for _, raw := range dd {
				if iso, err := NormalizeDate(raw); err == nil {
					allISO = append(allISO, iso)
				}
			}
		}
	} else {
		for _, raw := range dat.Dates {
			if iso, err := NormalizeDate(raw); err == nil {
				allISO = append(allISO, iso)
			}
		}
	}

	sort.Strings(allISO) // ascending
	var firstShow, lastShow string
	if len(allISO) > 0 {
		firstShow = allISO[0]
		lastShow = allISO[len(allISO)-1]
	}

	// Cities & countries via relation slugs (fallback to locations if relation empty)
	cityShows := make(map[string]int)       // slug -> count of shows
	countrySet := make(map[string]struct{}) // country slug -> presence

	if len(rel.DatesLocations) > 0 {
		for slug, dd := range rel.DatesLocations {
			cityShows[slug] += len(dd)
			parts := strings.Split(slug, "-")
			if len(parts) >= 2 {
				country := parts[len(parts)-1]
				countrySet[country] = struct{}{}
			}
		}
	} else if len(loc.Locations) > 0 {
		// We don't have per-date counts here; treat presence as 1 show per city.
		for _, slug := range loc.Locations {
			cityShows[slug] += 1
			parts := strings.Split(slug, "-")
			if len(parts) >= 2 {
				country := parts[len(parts)-1]
				countrySet[country] = struct{}{}
			}
		}
	}

	citiesPlayed := len(cityShows)
	countriesPlayed := len(countrySet)

	// Busiest year (from allISO)
	byYear := make(map[string]int, 8)
	for _, d := range allISO {
		byYear[d[:4]]++
	}
	var busiestYear string
	if len(byYear) > 0 {
		type kv struct {
			Y string
			N int
		}
		arr := make([]kv, 0, len(byYear))
		for y, n := range byYear {
			arr = append(arr, kv{y, n})
		}
		sort.Slice(arr, func(i, j int) bool {
			if arr[i].N != arr[j].N {
				return arr[i].N > arr[j].N
			}
			return arr[i].Y < arr[j].Y
		})
		busiestYear = arr[0].Y
	}

	// Top city
	var top *TopCity
	if len(cityShows) > 0 {
		type kv struct {
			Slug string
			N    int
		}
		arr := make([]kv, 0, len(cityShows))
		for s, n := range cityShows {
			arr = append(arr, kv{s, n})
		}
		sort.Slice(arr, func(i, j int) bool {
			if arr[i].N != arr[j].N {
				return arr[i].N > arr[j].N
			}
			// tie-breaker by label A→Z
			return strings.ToLower(LocationLabel(arr[i].Slug)) < strings.ToLower(LocationLabel(arr[j].Slug))
		})
		top = &TopCity{
			Slug:  arr[0].Slug,
			Label: LocationLabel(arr[0].Slug),
			Shows: arr[0].N,
		}
	}

	data := Insights{
		ID:                a.ID,
		Name:              a.Name,
		MemberCount:       memberCount,
		CareerLengthYears: careerYears,
		FirstShow:         firstShow,
		LastShow:          lastShow,
		CitiesPlayed:      citiesPlayed,
		CountriesPlayed:   countriesPlayed,
		BusiestYear:       busiestYear,
		TopCity:           top,
		GeneratedAt:       now.Format(time.RFC3339),
	}

	return Result{Data: data, Err: nil}
}
