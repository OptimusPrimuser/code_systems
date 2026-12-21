# Step 03: Background Cleanup & Safe Close

Lazy expiration keeps reads accurate, but expired keys that nobody reads again stay in memory forever. In this step, you add a background sweeper goroutine and an idempotent `Close()` method that shuts it down cleanly.

## Key Ideas

### 1. Why Lazy Expiry Alone Can Leak Memory

Imagine a write-once key representing a short-lived login token. If the user never requests it again, `Get` never runs for that key, so the entry sits inside `items` indefinitely.

A **background sweeper** acts like a janitor making timed rounds: every `cleanupInterval`, it checks `items` and removes entries whose deadline has passed.

### 2. Running a Periodic Sweeper Without Leaking a Goroutine

A background goroutine must always have a clear stop signal. Combine three standard library pieces:
- **`time.NewTicker(interval)`** with `defer ticker.Stop()` so the timer releases its resources when the loop exits.
- **`stopCh chan struct{}`** closed inside **`sync.Once`** so `Close()` can be called multiple times from different goroutines without panicking.
- **`sync.WaitGroup`** so `Close()` waits until the sweeper goroutine has completely finished exiting before returning.

```mermaid
graph LR
  New[New with positive interval] -->|wg.Add 1| Loop[Sweeper Goroutine]
  Loop -->|ticker.C fires| Sweep[Lock and delete expired entries]
  Sweep --> Loop
  Close[Close called] -->|sync.Once closes stopCh| Loop
  Loop -->|defer ticker.Stop and wg.Done| Exit[Goroutine exits]
  Close -->|wg.Wait| Returned[Close returns safely]
```

Here is the same lifecycle pattern on an unrelated `HeartbeatWorker` example:

```go
type HeartbeatWorker struct {
	stopCh    chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
}

func StartHeartbeat(interval time.Duration) *HeartbeatWorker {
	w := &HeartbeatWorker{stopCh: make(chan struct{})}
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
				case <-w.stopCh:
					return
				}
			}
		}()
	}
	return w
}

func (w *HeartbeatWorker) Stop() {
	w.closeOnce.Do(func() {
		close(w.stopCh)
	})
	w.wg.Wait()
}
```

### 3. Handling Non-Positive Intervals

When `cleanupInterval <= 0`, do not spawn a goroutine at all. Calling `Close()` still closes `stopCh` once and returns right away from `wg.Wait()` (because the wait group counter is already `0`).

## Your Task

Edit `<project-dir>/cache.go`:

- Add `stopCh chan struct{}`, `closeOnce sync.Once`, and `wg sync.WaitGroup` fields to `Cache`.
- Initialize `stopCh` in `New`. Only when `cleanupInterval > 0`, call `c.wg.Add(1)` and launch your sweeper goroutine.
- In the sweeper loop, call `defer c.wg.Done()` and `defer ticker.Stop()`, loop over `select` on `<-ticker.C` and `<-c.stopCh`, and delete every key where `!now.Before(e.expiresAt)` while holding `c.mu.Lock()`.
- Implement `Close()` using `c.closeOnce.Do(func() { close(c.stopCh) })` followed by `c.wg.Wait()`.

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
