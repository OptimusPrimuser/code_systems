# Systems Coding 01 — Thread-Safe TTL Cache + Singleflight (Go)

Build a generic, race-free in-memory TTL cache with **thundering-herd coalescing** (`GetOrLoad`) in pure Go stdlib. Open this folder directly in VS Code, implement `cache.go` phase by phase, verify with `go test -race`, and push your branch as a PR.

```bash
code /home/optimus/Documents/Projects/code_systems-ttl-cache/systems_coding/01_ttl_cache_singleflight
```

---

## How `GetOrLoad` Works

When many callers ask for the same missing or expired key at the same time, only **one** loader runs; the rest wait on its completion signal and share the result. Different keys never block each other.

```mermaid
graph LR
    Callers[Concurrent Callers] --> Hit{Fresh in Cache}
    Hit -->|Yes| Return[Return Cached Value]
    Hit -->|No| Flight{Load In Flight}
    Flight -->|No| Start[Register Call and Run Loader]
    Flight -->|Yes| Wait[Wait for Done Signal or Caller Ctx]
    Start --> Store[Store on Success and Clear In Flight]
    Store --> Notify[Close Done Channel]
    Notify --> Wait
    Notify --> Return
```

```text
Concurrent Callers -> Fresh in Cache?
  |-- Yes -> Return Cached Value
  `-- No  -> Load In Flight?
               |-- No  -> Register Call -> Run Loader -> Store on Success & Clear In Flight -> Close Done Channel
               `-- Yes -> Wait for Done Channel or Caller Ctx
```

---

## Public API Contract (`cache.go`)

```go
package ttlcache

var ErrNotImplemented = errors.New("not implemented")

type Cache[K comparable, V any] struct { ... }

func New[K comparable, V any](cleanupInterval time.Duration) *Cache[K, V]
func (c *Cache[K, V]) Get(key K) (V, bool)
func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration)
func (c *Cache[K, V]) Delete(key K)
func (c *Cache[K, V]) Len() int
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, ttl time.Duration, loader func(context.Context) (V, error)) (V, error)
func (c *Cache[K, V]) Close()
```

---

## 4-Phase Roadmap (~45 min Total)

Work through one phase at a time. Each phase has its own test file and must pass under `-race`.

| Phase | Goal | Test Command | Time |
| :--- | :--- | :--- | :---: |
| **Phase 1** | Thread-safe `Get`, `Set`, `Delete`, `Len` & lazy expiry | `go test -race -v -run TestPhase1 ./...` | `~10m` |
| **Phase 2** | Background eviction loop & idempotent `Close()` | `go test -race -v -run TestPhase2 ./...` | `~10m` |
| **Phase 3** | Singleflight `GetOrLoad` coalescing & lock granularity | `go test -race -v -run TestPhase3 ./...` | `~15m` |
| **Phase 4** | Caller cancel isolation, panic safety & stress test | `go test -race -v -run TestPhase4 ./...` | `~10m` |

### Phase 1 — Thread-Safe Core & Lazy Expiration
- Store each entry alongside its expiration timestamp (`time.Time`).
- Protect the map with a read/write lock so concurrent readers do not block each other.
- Return `(zero, false)` for expired entries on `Get`, and treat `ttl <= 0` in `Set` as *"do not store"* (or evict any existing key).
- Keep `Len()` honest about expired entries or let Phase 2's sweeper prune them cleanly.
- Verify: `go test -race -v -run TestPhase1 ./...`

### Phase 2 — Background Eviction & Idempotent `Close()`
- If `cleanupInterval > 0`, start **one** background goroutine using a ticker to scan and delete expired entries.
- If `cleanupInterval <= 0`, do not spawn a background goroutine.
- Make `Close()` safe to call multiple times, and block until the background goroutine has exited so no goroutines leak.
- Verify: `go test -race -v -run TestPhase2 ./...`

### Phase 3 — Singleflight Coalescing (`GetOrLoad`) & Lock Granularity
- Check the cache first; on a miss or expired entry, coordinate per-key loads via an in-flight map of call records so `N` concurrent callers on the same key invoke `loader` **only once**.
- **Never hold the cache lock while `loader` runs** — loads for distinct keys must execute in parallel.
- If `loader` returns an error, **do not cache it**; clear the in-flight entry, unblock all waiters with that error, and allow the next call to retry.
- Verify: `go test -race -v -run TestPhase3 ./...`

### Phase 4 — Caller Cancel Isolation & Panic Safety
- If Caller 1's `ctx` is already canceled before starting work, return `ctx.Err()` immediately without invoking `loader`.
- If Caller 1's `ctx` cancels while waiting on a shared load, Caller 1 must return `ctx.Err()` promptly **without canceling Caller 2's shared load** (think carefully about which context you pass to `loader`).
- If `loader` panics, **recover cleanly**, remove the in-flight entry, and unblock all waiting goroutines with an error so nothing deadlocks and later calls recover cleanly.
- Verify the full suite: `go test -race -count=5 -v ./...`

---

## Submitting as a PR

Once every phase passes under `go test -race -count=5 ./...`:

```bash
cd /home/optimus/Documents/Projects/code_systems-ttl-cache
git status
git add systems_coding/01_ttl_cache_singleflight/cache.go
git commit -m "Implement Phase 1-4 TTL cache with singleflight coalescing"
git push -u origin feat/ttl-cache-singleflight
gh pr create --title "Add Go TTL cache + singleflight systems coding challenge" --body "Implements 4-phase thread-safe TTL cache with singleflight coalescing, caller-cancel isolation, panic recovery, and -race tests."
```
