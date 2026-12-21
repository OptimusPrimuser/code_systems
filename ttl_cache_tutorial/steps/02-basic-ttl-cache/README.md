# Step 02: Basic TTL Cache & Lazy Expiry

In this step, you implement the core cache operations (`New`, `Set`, `Get`, `Delete`, `Len`) with safe concurrent access and lazy expiration.

## Key Ideas

### 1. Expiration Dates and Lazy Cleanup

Think of a cached value like a coat-check ticket stamped with an expiration time. When you store a value with a duration `ttl`, you compute its deadline once (`time.Now().Add(ttl)`) and save both together.

With **lazy expiration**, `Get` checks that stamp when someone asks for the key. If the deadline has passed, `Get` deletes the stale entry right then and reports a miss. You do not need a background timer yet for reads to stay accurate.

### 2. Sharing a Map Safely Across Goroutines

A Go `map` is not safe when multiple goroutines read and write it at the same time—the runtime crashes with a fatal error. A `sync.RWMutex` solves this:
- Multiple readers can hold `RLock` together (fast reads).
- A writer holding `Lock` gets exclusive access (safe updates and deletes).

Notice the subtle race when deleting an expired entry inside `Get`: between releasing `RLock` and acquiring `Lock`, another goroutine might overwrite the key with a fresh value. Always **re-check** the deadline under `Lock` before deleting.

```mermaid
graph LR
  Start[Get key] --> RLock[Acquire RLock]
  RLock --> Found{Entry exists}
  Found -->|no| Miss[Unlock and return miss]
  Found -->|yes| Fresh{Before expiresAt}
  Fresh -->|yes| Hit[Unlock and return value]
  Fresh -->|no| WLock[Release RLock and acquire Lock]
  WLock --> Recheck{Still expired}
  Recheck -->|yes| Del[Delete key]
  Recheck -->|no| Keep[Keep newer entry]
  Del --> Done[Unlock and return miss]
  Keep --> Done
```

Here is the same read-then-upgrade pattern on an unrelated `LockerBoard` example:

```go
type LockerBoard struct {
	mu    sync.RWMutex
	notes map[string]string
}

func (b *LockerBoard) TakeIfPrefix(id, prefix string) bool {
	b.mu.RLock()
	note, ok := b.notes[id]
	b.mu.RUnlock()
	if !ok || !strings.HasPrefix(note, prefix) {
		return false
	}

	b.mu.Lock()
	if cur, exists := b.notes[id]; exists && strings.HasPrefix(cur, prefix) {
		delete(b.notes, id)
	}
	b.mu.Unlock()
	return true
}
```

### 3. Edge Cases Worth Handling Early

- **Non-positive TTL (`ttl <= 0`)**: Treat a zero or negative duration as immediately expired—remove any existing entry for that key and do not store a new one.
- **Overwriting a key**: Setting an existing key replaces both its value and its expiration time; `Len()` should still count it once.
- **Accurate `Len()`**: Count only entries whose deadline is still in the future at the moment `Len()` reads them.

> **Trade-off note on `Len()`:** Because lazy expiration leaves unread expired keys inside `items`, `len(c.items)` can over-report. This tutorial uses an exact `O(N)` scan under `RLock`—keep it read-only so it does not hold a write lock while counting. At very large cache sizes, an `O(N)` scan stalls writers while `RLock` is held. In production systems, two common alternatives are:
> - **Approximate `O(1)` count**: Return `len(c.items)` directly and let the background sweeper (Step 03) bound how long expired entries linger.
> - **Expiration min-heap**: Track entries ordered by `expiresAt` alongside the map so you can pop `k` expired keys in `O(k log N)` time, at the cost of `O(log N)` updates on `Set`/`Delete`/overwrite and extra bookkeeping.

## Your Task

Edit `<project-dir>/cache.go`:

- Use the `sync.RWMutex` field on `Cache` and initialize the `items` map inside `New`.
- **`Set(key, val, ttl)`**: Lock for writing. If `ttl <= 0`, delete `key` and return. Otherwise store `val` with `expiresAt: time.Now().Add(ttl)`.
- **`Get(key)`**: Read under `RLock`. If missing, return the zero value and `false`. If `now.Before(e.expiresAt)`, return `e.val, true`. Otherwise acquire `Lock`, re-check that the stored entry is still expired before deleting it, unlock, and return zero and `false`.
- **`Delete(key)`**: Remove `key` from `items` under `Lock`.
- **`Len()`**: Take a single timestamp `now := time.Now()`, hold `RLock`, and count entries where `now.Before(e.expiresAt)`.

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/02-basic-ttl-cache/test.sh
```

### Expected Output

```text
=== Step 02: Verifying Basic TTL Cache & Lazy Expiry ===
[PASS] File .../cache.go contains 'sync.'
[PASS] File .../cache.go contains 'map['
[PASS] TestPhase1_* passed with -race

Summary: 3 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/cache.go`](../../solution/cache.go).
