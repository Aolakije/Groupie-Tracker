package platform

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Loader is a function that returns a fresh value for the cache key.
type Loader func(ctx context.Context) (any, error)

// Cache is a tiny in-memory TTL cache with:
// - GetOrLoad: returns fresh value if present; otherwise runs loader().
// - singleflight: concurrent calls for the same key share one loader.
// - stale-on-error: if loader fails but we have an old value, we serve it.
// - disable switch: if enabled=false, loader is always called (no caching).
type Cache struct {
	enabled  bool
	mu       sync.Mutex
	items    map[string]entry
	inflight map[string]chan result
}

type entry struct {
	val any
	exp time.Time
}

type result struct {
	val any
	err error
}

func NewCache(enabled bool) *Cache {
	return &Cache{
		enabled:  enabled,
		items:    make(map[string]entry),
		inflight: make(map[string]chan result),
	}
}

// GetOrLoad returns a cached value or calls loader() to obtain it.
// If ttl==0 or cache disabled, it bypasses the cache.
// If the cached value is expired and loader() fails, but an old value exists,
// it returns the stale value without error (stale-on-error).
func (c *Cache) GetOrLoad(ctx context.Context, key string, ttl time.Duration, loader Loader) (any, error) {
	if !c.enabled || ttl <= 0 {
		// No caching
		return loader(ctx)
	}

	now := time.Now()

	// Fast path: fresh hit
	c.mu.Lock()
	if e, ok := c.items[key]; ok && now.Before(e.exp) {
		val := e.val
		c.mu.Unlock()
		return val, nil
	}

	// If another goroutine is already loading this key, wait for it
	if ch, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		select {
		case res := <-ch:
			if res.err != nil {
				// Loader failed: attempt to return any value currently stored (stale)
				c.mu.Lock()
				defer c.mu.Unlock()
				if e, ok := c.items[key]; ok && e.val != nil {
					return e.val, nil
				}
				return nil, res.err
			}
			return res.val, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	// We are the loader for this key
	ch := make(chan result, 1)
	c.inflight[key] = ch

	// Keep any previous value to potentially serve stale
	var stale any
	if e, ok := c.items[key]; ok {
		stale = e.val
	}
	c.mu.Unlock()

	// Run loader outside the lock
	val, err := loader(ctx)

	// Publish the result and update cache
	c.mu.Lock()
	defer c.mu.Unlock()
	// Ensure inflight entry is cleared
	if _, ok := c.inflight[key]; ok {
		delete(c.inflight, key)
	}

	if err == nil {
		c.items[key] = entry{val: val, exp: now.Add(ttl)}
		ch <- result{val: val, err: nil}
		close(ch)
		return val, nil
	}

	// Loader error: serve stale if we have it
	if stale != nil {
		ch <- result{val: stale, err: nil}
		close(ch)
		return stale, nil
	}

	ch <- result{val: nil, err: err}
	close(ch)
	return nil, err
}

// Invalidate deletes a key from the cache (optional helper).
func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// Get returns (value, true) if present and fresh; otherwise (nil, false).
func (c *Cache) Get(key string) (any, bool) {
	if !c.enabled {
		return nil, false
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok && now.Before(e.exp) {
		return e.val, true
	}
	return nil, false
}

// ErrNotFound is returned by Get when no fresh value is present (not used by GetOrLoad).
var ErrNotFound = errors.New("cache: not found")
