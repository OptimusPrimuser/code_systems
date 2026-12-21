package ttlcache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPhase3_CoalescesConcurrentCallers(t *testing.T) {
	c := New[string, string](time.Second)
	defer c.Close()

	var calls atomic.Int32
	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			v, err := c.GetOrLoad(context.Background(), "hot-key", time.Second, func(ctx context.Context) (string, error) {
				calls.Add(1)
				time.Sleep(50 * time.Millisecond)
				return "value", nil
			})
			if err != nil || v != "value" {
				t.Errorf("unexpected result: (%q, %v)", v, err)
			}
		}()
	}
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected loader called once across %d callers, got %d", n, got)
	}
	if v, ok := c.Get("hot-key"); !ok || v != "value" {
		t.Fatalf("expected loaded value to be cached, got (%q, %v)", v, ok)
	}
}

func TestPhase3_DifferentKeysDoNotBlock(t *testing.T) {
	c := New[string, string](time.Second)
	defer c.Close()

	started := make(chan struct{})
	doneSlow := make(chan error, 1)
	go func() {
		_, err := c.GetOrLoad(context.Background(), "slow", time.Second, func(ctx context.Context) (string, error) {
			close(started)
			time.Sleep(200 * time.Millisecond)
			return "slow-val", nil
		})
		doneSlow <- err
	}()

	select {
	case <-started:
	case err := <-doneSlow:
		t.Fatalf("slow loader exited before starting (err=%v)", err)
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timed out waiting for slow loader to start")
	}

	start := time.Now()
	v, err := c.GetOrLoad(context.Background(), "fast", time.Second, func(ctx context.Context) (string, error) {
		return "fast-val", nil
	})
	if err != nil || v != "fast-val" {
		t.Fatalf("fast key failed: (%q, %v)", v, err)
	}
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("fast key was blocked by slow key (%v)", elapsed)
	}

	select {
	case err := <-doneSlow:
		if err != nil {
			t.Fatalf("slow key failed: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for slow key to finish")
	}
}

func TestPhase3_LoaderErrorNotCached(t *testing.T) {
	c := New[string, int](time.Second)
	defer c.Close()

	boom := errors.New("db timeout")
	var calls atomic.Int32
	const n = 10
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := c.GetOrLoad(context.Background(), "flaky", time.Second, func(ctx context.Context) (int, error) {
				calls.Add(1)
				time.Sleep(30 * time.Millisecond)
				return 0, boom
			})
			if !errors.Is(err, boom) {
				t.Errorf("expected error %v, got %v", boom, err)
			}
		}()
	}
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected failing loader called once per wave, got %d", got)
	}
	if _, ok := c.Get("flaky"); ok {
		t.Fatalf("expected failed load not to be cached")
	}

	v, err := c.GetOrLoad(context.Background(), "flaky", time.Second, func(ctx context.Context) (int, error) {
		return 99, nil
	})
	if err != nil || v != 99 {
		t.Fatalf("expected retry to succeed with 99, got (%d, %v)", v, err)
	}
}

func TestPhase3_ReloadsAfterTTL(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	var calls atomic.Int32
	load := func(ctx context.Context) (int, error) {
		return int(calls.Add(1)), nil
	}

	v1, err := c.GetOrLoad(context.Background(), "k", 30*time.Millisecond, load)
	if err != nil || v1 != 1 {
		t.Fatalf("expected (1, nil), got (%d, %v)", v1, err)
	}
	v2, err := c.GetOrLoad(context.Background(), "k", 30*time.Millisecond, load)
	if err != nil || v2 != 1 {
		t.Fatalf("expected cached (1, nil), got (%d, %v)", v2, err)
	}

	time.Sleep(50 * time.Millisecond)
	v3, err := c.GetOrLoad(context.Background(), "k", 30*time.Millisecond, load)
	if err != nil || v3 != 2 {
		t.Fatalf("expected reloaded (2, nil) after TTL expiry, got (%d, %v)", v3, err)
	}
}
