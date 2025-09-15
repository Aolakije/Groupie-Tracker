package platform

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestCache_GetOrLoad_FreshAndStale(t *testing.T) {
	c := NewCache(true)
	key := "k1"
	var val atomic.Int64
	val.Store(0)

	loader := func(ctx context.Context) (any, error) {
		time.Sleep(10 * time.Millisecond)
		return val.Load(), nil
	}

	// miss -> load 0
	got, err := c.GetOrLoad(context.Background(), key, 50*time.Millisecond, loader)
	if err != nil {
		t.Fatalf("GetOrLoad miss err: %v", err)
	}
	if got.(int64) != 0 {
		t.Fatalf("got %v; want 0", got)
	}

	// hit (fresh)
	val.Store(1) // change source; cache should still serve old until expiry
	got, err = c.GetOrLoad(context.Background(), key, 50*time.Millisecond, loader)
	if err != nil || got.(int64) != 0 {
		t.Fatalf("fresh hit got %v err %v; want 0 nil", got, err)
	}

	// wait expiry
	time.Sleep(60 * time.Millisecond)

	// after expiry, loader runs and returns new value 1
	got, err = c.GetOrLoad(context.Background(), key, 50*time.Millisecond, loader)
	if err != nil || got.(int64) != 1 {
		t.Fatalf("post-expiry got %v err %v; want 1 nil", got, err)
	}
}

func TestCache_Singleflight_And_StaleOnError(t *testing.T) {
	c := NewCache(true)
	key := "k2"

	start := make(chan struct{})
	var calls atomic.Int64

	loader := func(ctx context.Context) (any, error) {
		calls.Add(1)
		<-start // block until we release all waiters
		return "ok", nil
	}

	// Spawn many concurrent callers
	n := 20
	errc := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() {
			_, err := c.GetOrLoad(context.Background(), key, 100*time.Millisecond, loader)
			errc <- err
		}()
	}

	time.Sleep(20 * time.Millisecond) // let them queue
	close(start)                      // allow loader to finish

	for i := 0; i < n; i++ {
		if err := <-errc; err != nil {
			t.Fatalf("call %d err: %v", i, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("loader calls=%d; want 1 (singleflight)", calls.Load())
	}

	// Now simulate loader error but with stale present; expect no error returned.
	badLoader := func(ctx context.Context) (any, error) {
		return nil, context.DeadlineExceeded
	}
	// force expiry
	time.Sleep(120 * time.Millisecond)

	got, err := c.GetOrLoad(context.Background(), key, 50*time.Millisecond, badLoader)
	if err != nil {
		t.Fatalf("expected stale fallback without error; got err %v", err)
	}
	if s, _ := got.(string); s != "ok" {
		t.Fatalf("expected stale value 'ok'; got %v", got)
	}
}
