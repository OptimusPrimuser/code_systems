package ttlcache

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPhase4_CallerCancelDoesNotBreakPeer(t *testing.T) {
	c := New[string, string](time.Second)
	defer c.Close()

	started := make(chan struct{})
	release := make(chan struct{})
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()

	errCh1 := make(chan error, 1)
	go func() {
		_, err := c.GetOrLoad(ctx1, "shared", time.Second, func(ctx context.Context) (string, error) {
			close(started)
			<-release
			return "ok", nil
		})
		errCh1 <- err
	}()

	select {
	case <-started:
	case err := <-errCh1:
		t.Fatalf("caller 1 returned before loader started (err=%v)", err)
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timed out waiting for shared loader to start")
	}

	resCh2 := make(chan string, 1)
	errCh2 := make(chan error, 1)
	go func() {
		v, err := c.GetOrLoad(context.Background(), "shared", time.Second, func(ctx context.Context) (string, error) {
			return "should-not-run", nil
		})
		resCh2 <- v
		errCh2 <- err
	}()

	time.Sleep(15 * time.Millisecond)
	cancel1()

	select {
	case err := <-errCh1:
		if !errors.Is(err, context.Canceled) {
			close(release)
			t.Fatalf("caller 1 expected context.Canceled, got %v", err)
		}
	case <-time.After(150 * time.Millisecond):
		close(release)
		t.Fatalf("caller 1 did not return promptly on context cancel")
	}

	close(release)

	select {
	case err := <-errCh2:
		if err != nil {
			t.Fatalf("caller 2 failed after caller 1 canceled: %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("caller 2 timed out after caller 1 canceled")
	}
	if v := <-resCh2; v != "ok" {
		t.Fatalf("caller 2 expected 'ok', got %q", v)
	}
}

func TestPhase4_AlreadyCanceledContextReturnsPromptly(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var called atomic.Bool
	_, err := c.GetOrLoad(ctx, "k", time.Second, func(ctx context.Context) (string, error) {
		called.Store(true)
		return "nope", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if called.Load() {
		t.Fatalf("expected loader not to run when caller context is already canceled")
	}
}

func TestPhase4_LoaderPanicDoesNotDeadlockWaiters(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 5)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("recovered caller panic: %v", r)
			}
		}()
		_, err := c.GetOrLoad(context.Background(), "boom", time.Second, func(ctx context.Context) (string, error) {
			close(started)
			<-release
			panic("unexpected loader panic")
		})
		done <- err
	}()

	select {
	case <-started:
	case err := <-done:
		t.Fatalf("loader returned before starting (err=%v)", err)
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timed out waiting for loader to start")
	}

	for i := 0; i < 4; i++ {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					done <- fmt.Errorf("recovered waiter panic: %v", r)
				}
			}()
			_, err := c.GetOrLoad(context.Background(), "boom", time.Second, func(ctx context.Context) (string, error) {
				return "should-not-run", nil
			})
			done <- err
		}()
	}

	time.Sleep(15 * time.Millisecond)
	close(release)

	for i := 0; i < 5; i++ {
		select {
		case err := <-done:
			if err == nil {
				t.Fatalf("expected non-nil error after loader panic")
			}
		case <-time.After(300 * time.Millisecond):
			t.Fatalf("deadlock: only %d/5 callers returned after loader panic", i)
		}
	}

	// Subsequent call must succeed after inflight entry is cleared.
	v, err := c.GetOrLoad(context.Background(), "boom", time.Second, func(ctx context.Context) (string, error) {
		return "recovered", nil
	})
	if err != nil || v != "recovered" {
		t.Fatalf("expected subsequent load to recover with 'recovered', got (%q, %v)", v, err)
	}
}

func TestPhase4_HighConcurrencyStress(t *testing.T) {
	c := New[string, int](10 * time.Millisecond)
	defer c.Close()

	var wg sync.WaitGroup
	var succeeded atomic.Int32
	for g := 0; g < 64; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				key := fmt.Sprintf("hot-%d", i%16)
				switch i % 4 {
				case 0:
					c.Set(key, id+i, 25*time.Millisecond)
				case 1:
					_, _ = c.Get(key)
				case 2:
					c.Delete(key)
				case 3:
					v, err := c.GetOrLoad(context.Background(), key, 25*time.Millisecond, func(ctx context.Context) (int, error) {
						time.Sleep(time.Millisecond)
						return id + i, nil
					})
					if err == nil && v >= 0 {
						succeeded.Add(1)
					}
				}
			}
		}(g)
	}
	wg.Wait()

	if succeeded.Load() == 0 {
		t.Fatalf("expected at least some GetOrLoad calls to succeed under stress")
	}
}
