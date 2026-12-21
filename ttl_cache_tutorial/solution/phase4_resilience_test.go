package ttlcache

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPhase4_CallerCancelDoesNotPoisonPeers(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	started := make(chan struct{})
	release := make(chan struct{})

	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel2()

	err1Ch := make(chan error, 1)
	res2Ch := make(chan struct {
		val string
		err error
	}, 1)

	go func() {
		_, err := c.GetOrLoad(ctx1, "shared", time.Second, func(loadCtx context.Context) (string, error) {
			close(started)
			select {
			case <-release:
				return "shared-value", nil
			case <-loadCtx.Done():
				return "", loadCtx.Err()
			}
		})
		err1Ch <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatalf("loader did not start in time")
	}

	go func() {
		val, err := c.GetOrLoad(ctx2, "shared", time.Second, func(context.Context) (string, error) {
			return "unexpected-second-load", nil
		})
		res2Ch <- struct {
			val string
			err error
		}{val: val, err: err}
	}()

	// Give caller 2 a moment to attach to the in-flight call.
	time.Sleep(30 * time.Millisecond)
	cancel1()

	select {
	case err := <-err1Ch:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("caller 1 expected context.Canceled, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("caller 1 did not return promptly after cancellation")
	}

	close(release)

	select {
	case res := <-res2Ch:
		if res.err != nil {
			t.Fatalf("caller 2 failed after caller 1 canceled: %v", res.err)
		}
		if res.val != "shared-value" {
			t.Fatalf("caller 2 got %q, want %q", res.val, "shared-value")
		}
	case <-time.After(time.Second):
		t.Fatalf("caller 2 did not finish in time")
	}

	if v, ok := c.Get("shared"); !ok || v != "shared-value" {
		t.Fatalf("expected cached value (shared-value, true), got (%q, %v)", v, ok)
	}
}

func TestPhase4_LoaderPanicRecoveredNoDeadlock(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	started := make(chan struct{})
	release := make(chan struct{})
	errCh := make(chan error, 2)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := c.GetOrLoad(ctx, "boom", time.Second, func(context.Context) (string, error) {
			close(started)
			<-release
			panic("boom")
		})
		errCh <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatalf("panicking loader did not start in time")
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := c.GetOrLoad(ctx, "boom", time.Second, func(context.Context) (string, error) {
			return "should-not-run", nil
		})
		errCh <- err
	}()

	time.Sleep(30 * time.Millisecond)
	close(release)

	for i := 0; i < 2; i++ {
		select {
		case err := <-errCh:
			if err == nil {
				t.Fatalf("expected non-nil error from panicking loader")
			}
		case <-time.After(time.Second):
			t.Fatalf("caller deadlocked waiting on panicking loader")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, err := c.GetOrLoad(ctx, "boom", time.Second, func(context.Context) (string, error) {
		return "after-panic", nil
	})
	if err != nil || v != "after-panic" {
		t.Fatalf("expected healthy load after panic, got (%q, %v)", v, err)
	}
}

func TestPhase4_HighConcurrencyMixedStress(t *testing.T) {
	c := New[string, int](15 * time.Millisecond)
	defer c.Close()

	const workers = 24
	deadline := time.Now().Add(250 * time.Millisecond)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			i := 0
			for time.Now().Before(deadline) {
				key := fmt.Sprintf("k-%d", (id+i)%8)
				switch (id + i) % 6 {
				case 0:
					c.Set(key, i, 25*time.Millisecond)
				case 1:
					_, _ = c.Get(key)
				case 2:
					c.Delete(key)
				case 3:
					_ = c.Len()
				case 4:
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
					_, _ = c.GetOrLoad(ctx, key, 30*time.Millisecond, func(context.Context) (int, error) {
						time.Sleep(2 * time.Millisecond)
						if i%7 == 0 {
							return 0, errors.New("transient error")
						}
						if i%13 == 0 {
							panic("transient panic")
						}
						return i, nil
					})
					cancel()
				case 5:
					ctx, cancel := context.WithCancel(context.Background())
					if i%2 == 0 {
						cancel()
					}
					_, _ = c.GetOrLoad(ctx, key, 20*time.Millisecond, func(context.Context) (int, error) {
						return id, nil
					})
					cancel()
				}
				i++
			}
		}(w)
	}

	wg.Wait()
}
