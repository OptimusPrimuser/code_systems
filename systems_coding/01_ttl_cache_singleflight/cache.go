package ttlcache

import (
	"context"
	"errors"
	"time"
)

// ErrNotImplemented is returned by starter stubs before each phase is implemented.
var ErrNotImplemented = errors.New("not implemented")

// Cache is a generic, concurrency-safe in-memory TTL cache with singleflight
// load coalescing.
type Cache[K comparable, V any] struct {
	// Phase 1: add entry map + synchronization primitive
	// Phase 2: add shutdown signal + WaitGroup/done tracking for cleanup goroutine
	// Phase 3: add inflight map tracking per-key concurrent loads
}

// New creates a Cache. If cleanupInterval > 0, a background goroutine removes
// expired entries every cleanupInterval until Close is called.
func New[K comparable, V any](cleanupInterval time.Duration) *Cache[K, V] {
	return &Cache[K, V]{}
}

// Get returns the value for key and true if it exists and has not expired.
// Expired entries return the zero value and false.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	var zero V
	return zero, false
}

// Set stores val under key for ttl duration. If ttl <= 0, key must not be
// stored (and any existing entry for key should be removed).
func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration) {}

// Delete removes key from the cache if present.
func (c *Cache[K, V]) Delete(key K) {}

// Len returns the number of entries currently stored in the cache map.
func (c *Cache[K, V]) Len() int {
	return 0
}

// GetOrLoad returns a fresh cached value for key if available. Otherwise it
// coalesces concurrent loads for the same key so loader executes once per
// in-flight wave, without holding the cache lock during loader execution.
//
// Phase 3: coalesce concurrent callers, run distinct keys in parallel, do not
// cache loader errors, and reload after TTL expires.
// Phase 4: isolate caller context cancellation from peer waiters and recover
// cleanly if loader panics so waiters never deadlock.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, ttl time.Duration, loader func(context.Context) (V, error)) (V, error) {
	var zero V
	return zero, ErrNotImplemented
}

// Close stops the background cleanup goroutine if running and waits for it to
// exit. Close must be safe to call multiple times.
func (c *Cache[K, V]) Close() {}
