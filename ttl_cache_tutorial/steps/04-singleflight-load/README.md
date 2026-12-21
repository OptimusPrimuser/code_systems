# Step 04: Singleflight Loading

When a popular key expires, dozens of callers can miss the cache at the exact same millisecond and all hit the backend database together. In this step, you implement `GetOrLoad` with **singleflight** coalescing so only one load runs per key at a time.

## Key Ideas

### 1. The Cache Stampede Problem

Imagine ten diners at the same table all ordering the daily special at the same moment. Instead of sending ten separate waiters to the kitchen, one waiter makes one trip and shares the result with everyone waiting at the table.

Without singleflight, a cache miss under traffic triggers a **stampede** of identical backend calls. With singleflight, concurrent callers asking for the same key share a single in-flight load.

### 2. Tracking In-Flight Loads Per Key

Add a second map—`inflight map[K]*call[V]`—protected by the same mutex `c.mu`. Each `call[V]` holds:
- `done chan struct{}` (closing a channel wakes every goroutine waiting on it at once)
- `val V` and `err error` (safe for waiters to read *after* `<-call.done` returns, because closing a channel happens-before receiving from it)

```mermaid
graph LR
  Req[GetOrLoad key] --> Check[Check items under Lock]
  Check -->|fresh hit| ReturnHit[Unlock and return value]
  Check -->|miss| Lookup{Key in inflight}
  Lookup -->|yes follower| UnlockWait[Unlock and wait on done channel]
  Lookup -->|no leader| Insert[Insert new call in inflight]
  Insert --> UnlockLoad[Unlock and run loader]
  UnlockLoad --> Finish[Lock delete inflight store if ok]
  Finish --> Broadcast[Unlock and close done channel]
  Broadcast --> UnlockWait
  UnlockWait --> ReturnRes[Return val and err]
```

Here is how closing a `chan struct{}` wakes multiple waiting goroutines on an unrelated `Ticket` example:

```go
type Ticket struct {
	ready chan struct{}
	msg   string
}

func PublishAndNotify(t *Ticket, msg string) {
	t.msg = msg    // written before close
	close(t.ready) // wakes every waiting goroutine
}

func WaitForTicket(t *Ticket) string {
	<-t.ready    // guaranteed to see the write above
	return t.msg
}
```

### 3. Never Hold the Cache Lock Across the Loader

A `loader` might take milliseconds or seconds doing network I/O. If you keep `c.mu` locked while `loader` runs:
- Every `Get` and `Set` for unrelated keys stalls.
- Two keys `"A"` and `"B"` cannot load in parallel—if `"A"` waits on anything involving `"B"`, the whole cache deadlocks.

Always release `c.mu` before calling `loader`, then re-acquire `c.mu` briefly at the end to remove the entry from `inflight` and store the value in `items`.

When `loader` returns an error:
- Do **not** store the error in `items`.
- Still delete the `inflight` entry and close `done` so waiting callers get the error and the next request can retry.

## Your Task

Edit `<project-dir>/cache.go`:

- Define `type call[V any] struct` with `done chan struct{}`, `val V`, and `err error`.
- Add `inflight map[K]*call[V]` to `Cache` and initialize it in `New`.
- Implement **`GetOrLoad(ctx, key, ttl, loader)`**:
  - Fast path: check `c.Get(key)` and return immediately on a hit.
  - Lock `c.mu` and **re-check** `c.items[key]` (another caller may have finished storing it while you waited for the lock).
  - Check `c.inflight[key]`. If a call exists, unlock `c.mu`, wait on `<-inFlight.done`, and return `inFlight.val, inFlight.err`.
  - If no call exists, insert a new `&call[V]{done: make(chan struct{})}` into `c.inflight[key]` and unlock `c.mu`.
  - Call `loader(ctx)`. Then lock `c.mu`, delete `c.inflight[key]` (only if it still points to your call), store the value in `c.items` only if `err == nil && ttl > 0`, unlock `c.mu`, and close `inFlight.done`.
  - Keep `GetOrLoad` returning `(inFlight.val, inFlight.err)` for the leader too. (In Step 05, you will move the loader into a detached goroutine for cancellation isolation and panic recovery.)

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/04-singleflight-load/test.sh
```

### Expected Output

```text
=== Step 04: Verifying Singleflight Loading ===
[PASS] File .../cache.go contains 'chan struct{}'
[PASS] File .../cache.go contains 'GetOrLoad'
[PASS] TestPhase3_* passed with -race

Summary: 3 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
