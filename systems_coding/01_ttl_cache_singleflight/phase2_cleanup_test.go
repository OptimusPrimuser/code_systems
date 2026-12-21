package ttlcache

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestPhase2_BackgroundCleanupRemovesExpired(t *testing.T) {
	c := New[string, int](15 * time.Millisecond)
	defer c.Close()

	for i := 0; i < 20; i++ {
		c.Set(fmt.Sprintf("k-%d", i), i, 20*time.Millisecond)
	}
	if got := c.Len(); got != 20 {
		t.Fatalf("expected len=20 right after Set, got %d", got)
	}

	// Wait without calling Get; background cleaner must prune expired entries.
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if c.Len() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected background cleanup to prune all 20 expired entries, remaining len=%d", c.Len())
}

func TestPhase2_CloseStopsBackgroundGoroutine(t *testing.T) {
	// Let any prior test goroutines settle before measuring baseline.
	time.Sleep(20 * time.Millisecond)
	before := runtime.NumGoroutine()

	const instances = 5
	caches := make([]*Cache[string, int], 0, instances)
	for i := 0; i < instances; i++ {
		caches = append(caches, New[string, int](10*time.Millisecond))
	}

	time.Sleep(20 * time.Millisecond)
	during := runtime.NumGoroutine()
	if during < before+instances {
		t.Fatalf("expected at least %d background goroutines started (before=%d, during=%d)", instances, before, during)
	}

	for _, c := range caches {
		c.Close()
	}

	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutine leak after Close: before=%d, after=%d", before, runtime.NumGoroutine())
}

func TestPhase2_CloseIsIdempotent(t *testing.T) {
	c := New[string, int](10 * time.Millisecond)
	c.Close()
	c.Close()
	c.Close()
}

func TestPhase2_ZeroCleanupIntervalRunsNoCleaner(t *testing.T) {
	time.Sleep(20 * time.Millisecond)
	before := runtime.NumGoroutine()

	c := New[string, int](0)
	c.Set("a", 1, time.Second)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected (1, true), got (%v, %v)", v, ok)
	}

	if got := runtime.NumGoroutine(); got > before {
		t.Fatalf("expected no background goroutine when cleanupInterval=0 (before=%d, got=%d)", before, got)
	}
	c.Close()
	c.Close()
}
