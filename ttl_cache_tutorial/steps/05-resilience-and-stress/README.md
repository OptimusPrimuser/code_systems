# Step 05: Resilience & Race Stress Testing

Right now, in Step 04, the leader runs `loader(ctx)` synchronously on its own goroutine using its own `ctx`. Two subtle production failures break that implementation:
1. One impatient caller cancels its context and **poisons the shared load** for every other caller waiting on the same key.
2. A panicking `loader` **crashes the entire process** or leaves every waiting caller **hung forever**.

In this step, you fix both inside `GetOrLoad`, remove the unused `ErrNotImplemented` variable in `<project-dir>/cache.go`, and stress-test the entire cache under the race detector.

## Key Ideas

### 1. Isolating Caller Cancellation

Think back to the shared dinner order. If Diner 1 gets a phone call and leaves the table early, the kitchen should **not** throw away the dish that Diner 2 is still waiting for.

In Step 04, `loader(ctx)` runs with Caller 1's `ctx`. If Caller 1 has a short timeout (or closes their browser tab) while Caller 2 is still happy to wait, Caller 1's cancellation aborts the shared DB/API call inside `loader` and causes Caller 2 to fail with `context.Canceled`—even though Caller 2 never canceled. That is what "poisoning the shared load" means.

To isolate callers from each other, combine three simple pieces:
- **Fail fast for already-canceled callers:** Check `if err := ctx.Err(); err != nil` at the very top of `GetOrLoad`. Because `ctx` is created upstream (for example, at the start of an HTTP request), earlier steps can use up the timeout or the client can disconnect before `GetOrLoad` is even called. Checking `ctx.Err()` first prevents a dead caller from spawning a detached `WithoutCancel` goroutine and kicking off a wasted backend load before immediately abandoning it at `select`.
- **Detach cancellation with `context.WithoutCancel(ctx)`:** This returns a derived context that keeps values (like trace IDs) from the leader's `ctx`, while detaching its cancel signal and deadline.
- **Run `loader` in its own goroutine and wait with `select`:** Running `loader(loadCtx)` in a separate goroutine does two things at once:
  1. A caller that cancels can return `ctx.Err()` **immediately** from `select` instead of staying blocked inside `loader`.
  2. The shared load keeps running to completion for all remaining callers (and still populates the cache on success).

Here is how the timeline plays out when Caller 1 cancels mid-flight:

```text
t =   0ms  Caller 1 calls GetOrLoad(ctx1, "shared", ...) -> creates inFlight, starts detached goroutine
                                                         -> waits in select on <-inFlight.done / <-ctx1.Done()

t =  10ms  Caller 2 calls GetOrLoad(ctx2, "shared", ...) -> finds inFlight (follower)
                                                         -> waits in select on <-inFlight.done / <-ctx2.Done()

t =  30ms  Caller 1 cancels ctx1 -> Caller 1's select exits immediately with context.Canceled
                                 -> detached goroutine is NOT canceled (uses WithoutCancel)

t = 100ms  Detached goroutine finishes loader(loadCtx) -> writes ("shared-value", nil)
                                                       -> deletes inflight["shared"], caches value
                                                       -> calls close(inFlight.done)
                                                       -> Caller 2 wakes up with ("shared-value", nil)
```

```mermaid
graph TD
  C1["Caller 1 cancels ctx1"] -->|"select exits early"| E1["Caller 1 returns context.Canceled"]
  C2["Caller 2 still waiting"] -->|"waits on done channel"| Wait["inFlight.done"]
  G["Detached goroutine with WithoutCancel"] -->|"finishes load and stores value"| Close["Delete inflight and close done"]
  Close --> Wait
  Wait --> E2["Caller 2 receives shared value"]
```

> **Trade-off note:** Using `context.WithoutCancel` means a started load always runs to completion and warms the cache, even if *every* caller cancels. In production systems with very expensive backend queries, you sometimes reference-count active waiters and cancel the shared load only when the last waiter leaves.

### 2. Recovering From a Panicking Loader

In Go, an unrecovered `panic` inside a spawned goroutine **crashes the entire process**—the parent goroutine that launched it cannot catch it. And even if something else stopped the goroutine without deleting `c.inflight[key]` and calling `close(inFlight.done)`, every waiting caller would stay stuck on `<-inFlight.done` forever.

Putting `recover()`, cleanup, and `close(inFlight.done)` in a **single `defer`** inside the detached goroutine guarantees all three steps run whether `loader` returns a value, returns an error, or panics.

Here is that same detached-worker pattern on an unrelated `startTask` example:

```go
type taskResult struct {
	done chan struct{}
	val  string
	err  error
}

func startTask(key string, work func() (string, error), cleanup func(res *taskResult)) *taskResult {
	res := &taskResult{done: make(chan struct{})}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				res.err = fmt.Errorf("task panicked: %v", r)
			}
			cleanup(res)    // remove from active map, cache only if res.err == nil
			close(res.done) // ALWAYS last: wakes all waiters with final val/err
		}()

		res.val, res.err = work()
	}()
	return res
}
```

### 3. Common Pitfalls

- **Putting `recover()` in the wrong goroutine (or inside a helper):** `recover()` only catches panics in the *same* goroutine where it is deferred, and it must be called directly inside the `defer func() { ... }()`.
- **Calling `close(inFlight.done)` too early:** `close(inFlight.done)` must be the **very last line** of the `defer`—after `recover()` sets `inFlight.err`, after deleting `c.inflight[key]`, and after storing in `c.items[key]`. If `loader` fails or panics and `close(inFlight.done)` runs *before* `delete(c.inflight, key)`, a woken caller that immediately retries can grab the old already-failed entry from `c.inflight` and fail again without ever calling `loader` (and closing before `recover()` writes `inFlight.err` races on `inFlight.err`).
- **Deleting `c.inflight[key]` on caller cancel instead of in the detached goroutine:** `c.inflight` tracks the lifetime of the *in-flight loader goroutine*, not any individual caller. If a canceling caller deleted `c.inflight[key]` while the detached goroutine was still running, a new caller arriving mid-flight would launch a duplicate `loader` and break singleflight.
- **Using `select` only for the leader:** Leaving followers on bare `<-inFlight.done` means a follower whose `ctx` cancels stays blocked until the load finishes. Put one shared `select` after the leader `if` block so both leader and followers exit promptly on `<-ctx.Done()`.
- **Deleting `c.inflight[key]` without checking identity:** Guard the delete with `if cur, ok := c.inflight[key]; ok && cur == inFlight` so a finishing goroutine can never accidentally delete a newer load's entry.
- **Leaving `ErrNotImplemented` behind:** `test.sh` explicitly checks that `ErrNotImplemented` has been removed from `cache.go`.

### 4. Stress-Testing Under the Race Detector

Concurrency bugs often pass once and fail on the third run. Running `go test -race -count=5 ./...` repeats all four phases five times with memory-access instrumentation enabled so intermittent races surface immediately. Phase 4 mixes concurrent `Set`, `Get`, `Delete`, `Len`, `GetOrLoad` (with cancellations, timeouts, errors, and panics), and background sweeping.

## Your Task

You only need **4 small updates** in `<project-dir>/cache.go` (leave `Get`, `Set`, `Delete`, `Len`, and `Close` untouched):

1. **Guard the top of `GetOrLoad`:** Return `zero, ctx.Err()` immediately if `ctx.Err() != nil`.
2. **Run the leader's `loader` in a detached goroutine:**
   - Create `loadCtx := context.WithoutCancel(ctx)`.
   - Spawn `go func()` that runs `inFlight.val, inFlight.err = loader(loadCtx)`.
   - Inside that goroutine's single `defer`:
     - Call `recover()` directly and convert any non-nil panic into an error assigned to `inFlight.err` (e.g., `fmt.Errorf("ttlcache: loader panic: %v", r)`).
     - Lock `c.mu`, delete `c.inflight[key]` only if `cur, ok := c.inflight[key]; ok && cur == inFlight`, write `c.items[key]` only when `inFlight.err == nil && ttl > 0`, and unlock `c.mu`.
     - Call `close(inFlight.done)` **last** so every waiter sees both `val`/`err` and the updated map state.
3. **Wait with `select` for both leader and followers:**
   ```go
   select {
   case <-inFlight.done:
   	return inFlight.val, inFlight.err
   case <-ctx.Done():
   	var zero V
   	return zero, ctx.Err()
   }
   ```
4. **Remove `ErrNotImplemented`** (and the `"errors"` import if it is no longer used).

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/05-resilience-and-stress/test.sh
```

### Expected Output

```text
=== Step 05: Verifying Resilience & Full Race Stress Suite ===
[PASS] File exists: .../cache.go
[PASS] File .../cache.go contains 'recover('
[PASS] File exists: .../cache.go
[PASS] File .../cache.go does not contain 'ErrNotImplemented'
[PASS] Full test suite passed with -race -count=5

Summary: 5 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
