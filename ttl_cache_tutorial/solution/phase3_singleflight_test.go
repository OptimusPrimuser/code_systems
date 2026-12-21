package ttlcache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPhase3_CoalescesConcurrentLoads(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	const callers = 20
	var calls atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup

	results := make([]string, callers)
	errs := make([]error, callers)

	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			<-start
			results[idx], errs[idx] = c.GetOrLoad(ctx, "hot", time.Second, func(context.Context) (string, error) {
				calls.Add(1)
				time.Sleep(50 * time.Millisecond)
				return "computed", nil
			})
		}(i)
	}

	close(start)
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected loader to be called exactly 1 time, got %d", got)
	}
	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d got unexpected error: %v", i, errs[i])
		}
		if results[i] != "computed" {
			t.Fatalf("caller %d got %q, want %q", i, results[i], "computed")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, err := c.GetOrLoad(ctx, "hot", time.Second, func(context.Context) (string, error) {
		calls.Add(1)
		return "stale", nil
	})
	if err != nil || v != "computed" || calls.Load() != 1 {
		t.Fatalf("expected cached hit without reloading: val=%q err=%v calls=%d", v, err, calls.Load())
	}
}

func TestPhase3_DistinctKeysRunInParallel(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	aStarted := make(chan struct{})
	bStarted := make(chan struct{})
	errCh := make(chan error, 2)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := c.GetOrLoad(ctx, "A", time.Second, func(context.Context) (string, error) {
			close(aStarted)
			select {
			case <-bStarted:
				return "valA", nil
			case <-time.After(time.Second):
				return "", errors.New("timed out waiting for key B loader (cache lock held across loader?)")
			}
		})
		errCh <- err
	}()

	go func() {
		select {
		case <-aStarted:
		case <-time.After(time.Second):
			errCh <- errors.New("timed out waiting for key A loader to start")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := c.GetOrLoad(ctx, "B", time.Second, func(context.Context) (string, error) {
			close(bStarted)
			return "valB", nil
		})
		errCh <- err
	}()

	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			t.Fatalf("parallel load failed: %v", err)
		}
	}
}

func TestPhase3_ErrorNotCachedAndRetryable(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	sentinel := errors.New("backend unavailable")
	var calls atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	const callers = 10
	errs := make([]error, callers)

	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			<-start
			_, errs[idx] = c.GetOrLoad(ctx, "flaky", time.Second, func(context.Context) (string, error) {
				calls.Add(1)
				time.Sleep(40 * time.Millisecond)
				return "", sentinel
			})
		}(i)
	}

	close(start)
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 failed loader call, got %d", got)
	}
	for i, err := range errs {
		if !errors.Is(err, sentinel) {
			t.Fatalf("caller %d expected sentinel error, got %v", i, err)
		}
	}

	if _, ok := c.Get("flaky"); ok {
		t.Fatalf("expected failed load not to be cached")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, err := c.GetOrLoad(ctx, "flaky", time.Second, func(context.Context) (string, error) {
		return "recovered", nil
	})
	if err != nil || v != "recovered" {
		t.Fatalf("expected retry to succeed with recovered, got (%q, %v)", v, err)
	}
}
