# Step 05: Resilience & Race Stress Testing

Two subtle production failures break naive singleflight implementations: one impatient caller canceling the shared load for everyone else, and a panicking loader leaving every waiter hung forever. In this step, you fix both and stress-test the entire cache under the race detector.

## Key Ideas

### 1. Isolating Caller Cancellation

Think back to the shared dinner order. If Diner 1 gets a phone call and leaves the table early, the kitchen should **not** throw away the dish that Diner 2 is still waiting for.

In Step 04, the leader ran `loader(ctx)` using Caller 1's `ctx`. If Caller 1 cancels `ctx`:
- `loader` fails with `context.Canceled`, poisoning Caller 2 and every other follower sharing that call.

To isolate callers:
- Run the loader inside its own goroutine using **`context.WithoutCancel(ctx)`** (keeps values, detaches cancellation).
- Have **both** the leader and every follower wait with `select` on `<-inFlight.done` and `<-ctx.Done()`.
- Also check `ctx.Err()` at the start of `GetOrLoad` so an already-canceled caller returns right away without starting work.

```mermaid
graph TD
  C1[Caller 1 cancels ctx1] -->|select exits early| E1[Caller 1 returns context.Canceled]
  C2[Caller 2 still waiting] -->|waits on done channel| Wait[inFlight.done]
  G[Detached goroutine with WithoutCancel] -->|finishes load and stores value| Close[Delete inflight and close done]
  Close --> Wait
  Wait --> E2[Caller 2 receives shared value]
```

### 2. Recovering From a Panicking Loader

If `loader` panics inside the detached goroutine without a `recover()`, two bad things happen:
1. Unrecovered panics in a spawned goroutine crash the entire process.
2. Even if caught improperly, if `delete(c.inflight, key)` and `close(inFlight.done)` do not run, every waiting goroutine hangs forever.

Putting `recover()`, `inflight` cleanup, conditional cache write, and `close(inFlight.done)` inside a single `defer` guarantees every waiter always wakes up with an error and future calls can retry cleanly.

Here is that panic-to-error pattern on an unrelated `runSafely` example:

```go
func runSafely(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("task panicked: %v", r)
		}
	}()
	return fn()
}
```

### 3. Stress-Testing Under the Race Detector

Concurrency bugs often pass once and fail on the third run. Running `go test -race -count=5 ./...` repeats all four phases five times with memory-access instrumentation enabled so intermittent races surface immediately.

## Your Task

Edit `<project-dir>/cache.go`:

- At the top of `GetOrLoad`, return `zero, ctx.Err()` if `ctx.Err() != nil`.
- When starting a new in-flight call (no entry in `c.inflight[key]`):
  - Create `loadCtx := context.WithoutCancel(ctx)`.
  - Spawn a goroutine that runs `inFlight.val, inFlight.err = loader(loadCtx)`.
  - Inside that goroutine's `defer`:
    - Call `recover()` and convert any non-nil panic into an error assigned to `inFlight.err`.
    - Lock `c.mu`, delete `c.inflight[key]` if it still points to `inFlight`, write `c.items[key]` only when `inFlight.err == nil && ttl > 0`, and unlock `c.mu`.
    - Call `close(inFlight.done)` last so every waiter observes both `val`/`err` and the updated map state.
- Have both the leader and followers wait using:
  ```go
  select {
  case <-inFlight.done:
  	return inFlight.val, inFlight.err
  case <-ctx.Done():
  	var zero V
  	return zero, ctx.Err()
  }
  ```
- Remove the unused `ErrNotImplemented` variable left over from the starter stub.

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/05-resilience-and-stress/test.sh
```

### Expected Output

```text
=== Step 05: Verifying Resilience & Full Race Stress Suite ===
[PASS] File .../cache.go contains 'recover('
[PASS] File .../cache.go does not contain 'ErrNotImplemented'
[PASS] Full test suite passed with -race -count=5

Summary: 3 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
