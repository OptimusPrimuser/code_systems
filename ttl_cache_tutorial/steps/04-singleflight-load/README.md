# Step 04: Singleflight Loading

When a popular key expires, dozens of callers can miss the cache at the exact same moment and all hit the backend database together. In this step, you implement `GetOrLoad` using the **singleflight** pattern.

**"Singleflight" is a concurrency pattern that deduplicates overlapping work for the same key:** you build it inside `Cache` by keeping a map of keys currently being fetched so concurrent callers wait on the one in-progress load instead of running `loader` again.

## Key Ideas

### 1. What `loader` Is and What Singleflight Does

`GetOrLoad` takes a **`loader`** callback (`type Loader[V any] func(ctx context.Context) (V, error)`). It is a function supplied by the caller that tells the cache how to fetch the value when it is missing or expired (for example, from a database or an HTTP API):

```go
user, err := userCache.GetOrLoad(ctx, "user:42", 5*time.Minute, func(ctx context.Context) (User, error) {
	return db.FetchUser(ctx, "user:42")
})
```

On a cache hit, `GetOrLoad` returns the cached value and never calls `loader`.

Inside `GetOrLoad`, `Loader[V]` is simply a function type that you call like any normal function (`val, err := loader(ctx)`). `loader` itself knows nothing about caching or concurrency—`GetOrLoad` is what prevents duplicate concurrent calls.

Two terms make the rest of this step simple:
- **"In flight"** means a `loader` call that has started and has not returned yet.
- **Singleflight** means allowing at most **one** in-flight `loader` call per key at a time. That means one `loader` call per overlapping burst of misses on the same key—*not* once forever. Once the TTL expires (or a load returns an error), the next miss triggers a fresh load, and requests for different keys load in parallel.

Think of ten diners at the same table all ordering the daily special at the same moment. Instead of sending ten waiters to the kitchen, one waiter makes one trip and shares the result with everyone at the table.

Here is how concurrent requests play out when `loader` takes 100ms:

```text
t =   0ms  Req 1 asks for "user:42" -> miss, not in inflight (leader)
                                    -> puts &call{done: ch} in inflight["user:42"]
                                    -> unlocks c.mu and starts loader()

t =  10ms  Req 2 asks for "user:42" -> miss, FOUND in inflight["user:42"] (follower)
                                    -> skips loader(), waits on <-ch

t =  20ms  Req 3 asks for "user:42" -> miss, FOUND in inflight["user:42"] (follower)
                                    -> skips loader(), waits on <-ch

t =  25ms  Req 4 asks for "user:99" -> miss, NOT in inflight (different key)
                                    -> starts its own loader() in parallel

t = 100ms  Req 1's loader() returns (Alice, nil):
           1. Writes val=Alice, err=nil into the shared call struct
           2. Locks c.mu -> deletes inflight["user:42"], stores Alice in items["user:42"]
           3. Unlocks c.mu -> calls close(ch)
           -> Req 1, Req 2, and Req 3 ALL wake up and return (Alice, nil)
```

### 2. How to Track In-Flight Loads Per Key

Think of `inflight` as a **"currently fetching" board**, one slot per key. Add `inflight map[K]*call[V]` to `Cache` (protected by the same `c.mu` mutex), where each `call[V]` holds `done chan struct{}`, `val V`, and `err error`.

```mermaid
graph LR
  Req["GetOrLoad(key)"] --> Check["Check items under Lock"]
  Check -->|fresh hit| ReturnHit["Unlock and return value"]
  Check -->|miss| Lookup{"Key in inflight?"}
  Lookup -->|"yes (follower)"| UnlockWait["Unlock and wait on <-done"]
  Lookup -->|"no (leader)"| Insert["Insert new *call in inflight"]
  Insert --> UnlockLoad["Unlock and run loader"]
  UnlockLoad --> Finish["Lock, delete inflight, store if ok"]
  Finish --> Broadcast["Unlock and close(done)"]
  Broadcast --> UnlockWait
  UnlockWait --> ReturnRes["Return val and err"]
```

Here is the exact same pattern on an unrelated `WeatherFetcher` example:

```go
type job struct {
	done   chan struct{} // closed once result and err are written
	result string
	err    error
}

type WeatherFetcher struct {
	mu      sync.Mutex
	pending map[string]*job // "currently fetching" board, one slot per city
}

func (w *WeatherFetcher) GetWeather(city string, fetch func() (string, error)) (string, error) {
	// 1. Lock briefly to check or claim the slot for this city.
	w.mu.Lock()
	if j, running := w.pending[city]; running {
		// FOLLOWER: someone else is already fetching this city.
		// Unlock immediately so other cities aren't blocked, then wait.
		w.mu.Unlock()
		<-j.done
		return j.result, j.err
	}

	// LEADER: nobody is fetching this city yet — claim the slot before unlocking.
	j := &job{done: make(chan struct{})}
	w.pending[city] = j
	w.mu.Unlock()

	// 2. Run the slow fetch with NO lock held.
	j.result, j.err = fetch()

	// 3. Lock briefly to remove this city from the pending board.
	w.mu.Lock()
	delete(w.pending, city)
	w.mu.Unlock()

	// 4. Wake every waiting follower at once (after writing result and err).
	close(j.done)
	return j.result, j.err
}
```

Why each piece matters:
- **Why a map per key:** `"Tokyo"` and `"London"` get separate `job` structs and separate `done` channels, so different keys run in parallel.
- **Why a pointer (`*job` / `*call[V]`):** The leader and every follower must share the exact same struct in memory so followers see the result written by the leader.
- **Why `close(done)` instead of sending a value:** `make(chan struct{})` is unbuffered (capacity `0`), so `done <- struct{}{}` blocks forever when 0 followers are waiting and wakes only **1** follower when many wait. Closing a channel never blocks, wakes **all** waiters at once, and in Go guarantees every waiter safely sees the writes to `result` and `err` (or `val` and `err`) without needing another lock.

> **Trade-off note: single `Lock` vs. double-checked locking.**
> - **Single `Lock` (simpler):** Skip the initial `c.Get(key)` and check `c.items[key]` once under `c.mu.Lock()`. Zero redundancy and completely valid, though cache hits serialize under `Lock`.
> - **Double-checked locking (higher read concurrency):** Check `c.Get(key)` under `RLock` first, then re-check `c.items[key]` after acquiring `c.mu.Lock()`. The re-check is required because between `c.Get(key)` and `c.mu.Lock()`, a finishing leader can store into `c.items` and delete from `c.inflight`, leaving `running == false` even though the value is now cached.

### 3. Never Hold the Cache Lock Across `loader` (and Error Handling)

A `loader` might take milliseconds or seconds doing network I/O. If you keep `c.mu` locked while `loader` runs:
- Every `Get` and `Set` for unrelated keys stalls.
- Two keys `"A"` and `"B"` cannot load in parallel—and if `"A"` waits on anything involving `"B"`, the whole cache deadlocks.

Always unlock `c.mu` before calling `loader`, then lock it briefly at the end to remove the entry from `inflight` and store the value in `items`.

When `loader` returns an error:
- Do **not** store the error in `c.items`.
- Still delete the entry from `c.inflight` and call `close(inFlight.done)` so waiting callers receive the error and the next request can retry.

### Common Pitfalls

- **Don't split the `inflight` check and insert across `RLock` and `Lock`:** Checking `c.inflight` under `RLock`, unlocking, and inserting under `Lock` leaves a gap where multiple goroutines all see `running == false` and all call `loader`. Do the check and insert under **one** `c.mu.Lock()`, then unlock immediately before `loader(ctx)` or `<-inFlight.done`.
- **Don't call `c.Set()` or `c.Get()` while holding `c.mu.Lock()`:** Go mutexes are not re-entrant, so calling them while already locked self-deadlocks. Write `c.items[key] = ...` directly inside the locked block instead.
- **Order the finish sequence:** Write `val`/`err` → lock `c.mu` → `delete(c.inflight, key)` and store in `c.items[key]` (only if `err == nil && ttl > 0`) in the same locked block → unlock `c.mu` → `close(inFlight.done)` **last**. Closing before deleting lets a new caller grab the already-finished entry from `c.inflight`.

## Your Task

You only need **3 changes** in `<project-dir>/cache.go` (leave `Get`, `Set`, `Delete`, `Len`, and `Close` untouched):

1. Define `type call[V any] struct` with `done chan struct{}`, `val V`, and `err error`.
2. Add `inflight map[K]*call[V]` to `Cache` and initialize it in `New` (`inflight: make(map[K]*call[V])`).
3. Implement **`GetOrLoad(ctx, key, ttl, loader)`** (replacing the `ErrNotImplemented` stub):
   - **Fast path (optional):** Call `c.Get(key)` and return `(v, nil)` on a hit (you can skip this if you prefer the single-`Lock` approach below).
   - **Check under `c.mu.Lock()`:**
     - Check (or re-check) `c.items[key]`. If present and unexpired, unlock and return `(e.val, nil)`.
     - Check `c.inflight[key]`. If a call already exists, unlock `c.mu`, wait on `<-inFlight.done`, and return `(inFlight.val, inFlight.err)`.
     - Otherwise, create `inFlight := &call[V]{done: make(chan struct{})}`, store `c.inflight[key] = inFlight`, and unlock `c.mu`.
   - **Run `loader` unlocked:** Call `inFlight.val, inFlight.err = loader(ctx)`.
   - **Finish and wake waiters:** Lock `c.mu`, delete `c.inflight[key]` (only if it still points to your `inFlight` call), store the value in `c.items[key]` only if `inFlight.err == nil && ttl > 0`, unlock `c.mu`, call `close(inFlight.done)`, and return `(inFlight.val, inFlight.err)`. (In Step 05, you will move the loader into a detached goroutine for cancellation isolation and panic recovery.)

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/04-singleflight-load/test.sh
```

### Expected Output

```text
=== Step 04: Verifying Singleflight Loading ===
[PASS] File exists: .../cache.go
[PASS] File .../cache.go contains 'chan struct{}'
[PASS] File exists: .../cache.go
[PASS] File .../cache.go contains 'GetOrLoad'
[PASS] TestPhase3_* passed with -race

Summary: 5 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
