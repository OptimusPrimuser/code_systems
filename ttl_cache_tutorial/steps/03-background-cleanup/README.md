# Step 03: Background Cleanup & Safe Close

Lazy expiration keeps reads accurate, but expired keys that nobody reads again stay in memory forever. In this step, you add a background sweeper goroutine and an idempotent `Close()` method that shuts it down cleanly.

## Key Ideas

### 1. Why Lazy Expiry Alone Can Leak Memory

Imagine a write-once key representing a short-lived login token. If the user never requests it again, `Get` never runs for that key, so the entry sits inside `items` indefinitely.

A **background sweeper** acts like a janitor making timed rounds: every `cleanupInterval`, it checks `items` and removes entries whose deadline has passed.

### 2. Running a Periodic Sweeper Without Leaking a Goroutine

A background goroutine must always have a clear stop signal. Combine three standard library pieces:
- **`time.NewTicker(interval)`** (as `*time.Ticker`, created inside the goroutine) with `defer ticker.Stop()` so the timer releases its resources when the loop exits.
- **`context.WithCancel`** (`ctx, cancel := context.WithCancel(context.Background())`) so `Close()` can signal shutdown via `cancel()`—which is already idempotent and safe to call concurrently—and the sweeper exits on `<-ctx.Done()`.
- **`sync.WaitGroup`** with `wg.Add(1)` called **before** `go func()` and `defer wg.Done()` inside the goroutine so `Close()` blocks in `wg.Wait()` until the sweeper goroutine has completely exited.

A few subtle Go pitfalls are worth keeping in mind:
- **Why `ticker.Stop()` alone isn't enough:** `ticker.Stop()` does not close `ticker.C` (and `ticker.C` is receive-only), so without a separate stop signal (`<-ctx.Done()`) the goroutine blocks forever and leaks.
- **Never copy `time.Ticker` by value:** Dereferencing `*time.NewTicker(...)` or passing `time.Ticker` by value breaks internal runtime timer state and can crash; always keep it as `*time.Ticker`.
- **Order `wg.Add(1)` and defers carefully:** Call `wg.Add(1)` before `go func()` (not inside it) so an immediate `Close()` cannot race past `wg.Wait()`. Place `defer wg.Done()` above `defer ticker.Stop()` so LIFO defer order stops the ticker before `Close()` returns.

```mermaid
graph LR
  New["New with positive interval"] -->|wg.Add 1| Loop["Sweeper Goroutine"]
  Loop -->|ticker.C fires| Sweep["Lock and delete expired entries"]
  Sweep --> Loop
  Close["Close called"] -->|"cancel closes ctx.Done"| Loop
  Loop -->|"defer ticker.Stop then wg.Done"| Exit["Goroutine exits"]
  Close -->|wg.Wait| Returned["Close returns safely"]
```

Here is the same lifecycle pattern on an unrelated `HeartbeatWorker` example:

```go
type HeartbeatWorker struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func StartHeartbeat(interval time.Duration) *HeartbeatWorker {
	ctx, cancel := context.WithCancel(context.Background())
	w := &HeartbeatWorker{cancel: cancel}
	if interval > 0 {
		w.wg.Add(1)
		go func() {
			defer w.wg.Done()
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
					// perform periodic work here
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	return w
}

func (w *HeartbeatWorker) Stop() {
	w.cancel()
	w.wg.Wait()
}
```

> **Alternative: `stopCh` + `sync.Once`.** Closing a `stopCh chan struct{}` inside `sync.Once` is the lower-level equivalent (`context.WithCancel` wraps that same close-once channel pattern under the hood). [`solution/cache.go`](../../solution/cache.go) uses the `stopCh` + `sync.Once` variant; both approaches satisfy the same tests.

### 3. Handling Non-Positive Intervals

`time.NewTicker` **panics** for `interval <= 0`, so only create the ticker and launch the goroutine when `cleanupInterval > 0`. Calling `Close()` still calls `cancel()` safely and returns right away from `wg.Wait()` because the wait group counter is already `0`.

## Your Task

Edit `<project-dir>/cache.go`:

- Add `cancel context.CancelFunc` and `wg sync.WaitGroup` fields to `Cache` (or use `stopCh chan struct{}` + `closeOnce sync.Once` if you prefer the lower-level variant).
- Initialize `ctx, cancel := context.WithCancel(context.Background())` in `New`. Only when `cleanupInterval > 0`, call `c.wg.Add(1)` and launch your sweeper goroutine.
- In the sweeper goroutine, create `ticker := time.NewTicker(cleanupInterval)`, put `defer c.wg.Done()` above `defer ticker.Stop()`, loop over `select` on `<-ticker.C` and `<-ctx.Done()`, and delete every key where `!now.Before(e.expiresAt)` while holding `c.mu.Lock()`.
- Implement `Close()` by calling `c.cancel()` followed by `c.wg.Wait()`.

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/03-background-cleanup/test.sh
```

### Expected Output

```text
=== Step 03: Verifying Background Cleanup & Safe Close ===
[PASS] File .../cache.go contains 'NewTicker'
[PASS] File .../cache.go contains 'Close()'
[PASS] TestPhase2_* passed with -race

Summary: 3 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
