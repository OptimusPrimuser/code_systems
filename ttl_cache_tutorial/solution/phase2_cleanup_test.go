package ttlcache

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestPhase2_BackgroundSweeperEvictsExpired(t *testing.T) {
	c := New[string, int](20 * time.Millisecond)
	defer c.Close()

	for i := 0; i < 20; i++ {
		c.Set(fmt.Sprintf("exp-%d", i), i, 40*time.Millisecond)
	}
	c.Set("keep", 777, 2*time.Second)

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		c.mu.RLock()
		count := len(c.items)
		c.mu.RUnlock()
		if count == 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	c.mu.RLock()
	remaining := len(c.items)
	c.mu.RUnlock()
	if remaining != 1 {
		t.Fatalf("expected background sweeper to evict expired keys leaving 1 entry in map, got %d", remaining)
	}
	if v, ok := c.Get("keep"); !ok || v != 777 {
		t.Fatalf("expected surviving key (777, true), got (%d, %v)", v, ok)
	}
}

func TestPhase2_CloseIdempotentAndNoGoroutineLeak(t *testing.T) {
	time.Sleep(30 * time.Millisecond)
	baseline := runtime.NumGoroutine()

	const cacheCount = 10
	caches := make([]*Cache[string, int], cacheCount)
	for i := 0; i < cacheCount; i++ {
		caches[i] = New[string, int](10 * time.Millisecond)
	}

	var wg sync.WaitGroup
	for _, c := range caches {
		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func(target *Cache[string, int]) {
				defer wg.Done()
				target.Close()
			}(c)
		}
	}
	wg.Wait()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= baseline+2 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}

	t.Fatalf("goroutine leak detected: baseline=%d, current=%d", baseline, runtime.NumGoroutine())
}

func TestPhase2_DisabledBackgroundCleanup(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		c := New[string, string](interval)
		c.Set("k", "v", time.Second)
		if v, ok := c.Get("k"); !ok || v != "v" {
			t.Fatalf("expected (v, true) for interval %v, got (%q, %v)", interval, v, ok)
		}
		c.Close()
		c.Close()
	}
}
