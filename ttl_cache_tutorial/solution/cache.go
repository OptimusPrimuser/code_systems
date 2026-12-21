package ttlcache

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Loader fetches a value for a missing or expired cache key.
type Loader[V any] func(ctx context.Context) (V, error)

type entry[V any] struct {
	val       V
	expiresAt time.Time
}

type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// Cache is a generic, thread-safe in-memory TTL cache with optional background
// cleanup and per-key singleflight coalescing.
type Cache[K comparable, V any] struct {
	mu       sync.RWMutex
	items    map[K]entry[V]
	inflight map[K]*call[V]

	stopCh    chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
}

// New creates a Cache. If cleanupInterval > 0, a background goroutine sweeps
// expired entries on that interval until Close is called.
func New[K comparable, V any](cleanupInterval time.Duration) *Cache[K, V] {
	c := &Cache[K, V]{
		items:    make(map[K]entry[V]),
		inflight: make(map[K]*call[V]),
		stopCh:   make(chan struct{}),
	}
	if cleanupInterval > 0 {
		c.wg.Add(1)
		go c.sweepLoop(cleanupInterval)
	}
	return c
}

// Set stores val under key for ttl. If ttl <= 0, any existing key is removed
// and nothing is stored.
func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ttl <= 0 {
		delete(c.items, key)
		return
	}
	c.items[key] = entry[V]{
		val:       val,
		expiresAt: time.Now().Add(ttl),
	}
}

// Get returns the cached value for key if present and unexpired. Expired
// entries are lazily deleted.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	now := time.Now()

	c.mu.RLock()
	e, ok := c.items[key]
	c.mu.RUnlock()

	if !ok {
		var zero V
		return zero, false
	}
	if now.Before(e.expiresAt) {
		return e.val, true
	}

	c.mu.Lock()
	if cur, exists := c.items[key]; exists && !time.Now().Before(cur.expiresAt) {
		delete(c.items, key)
	}
	c.mu.Unlock()

	var zero V
	return zero, false
}

// Delete removes key from the cache if present.
func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

// Len returns the number of currently unexpired entries.
func (c *Cache[K, V]) Len() int {
	now := time.Now()
	c.mu.RLock()
	defer c.mu.RUnlock()

	count := 0
	for _, e := range c.items {
		if now.Before(e.expiresAt) {
			count++
		}
	}
	return count
}

// Close stops the background cleanup goroutine if running and waits for it to
// exit. Close is idempotent and safe to call concurrently.
func (c *Cache[K, V]) Close() {
	c.closeOnce.Do(func() {
		close(c.stopCh)
	})
	c.wg.Wait()
}

func (c *Cache[K, V]) sweepLoop(interval time.Duration) {
	defer c.wg.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.deleteExpired(time.Now())
		case <-c.stopCh:
			return
		}
	}
}

func (c *Cache[K, V]) deleteExpired(now time.Time) {
	c.mu.Lock()
	for k, e := range c.items {
		if !now.Before(e.expiresAt) {
			delete(c.items, k)
		}
	}
	c.mu.Unlock()
}

// GetOrLoad returns a cached value when available or invokes loader once for
// all concurrent misses on the same key. Errors and recovered panics are never
// cached. Canceling ctx stops only the calling goroutine from waiting; it does
// not cancel the shared loader for peer callers.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, ttl time.Duration, loader Loader[V]) (V, error) {
	if err := ctx.Err(); err != nil {
		var zero V
		return zero, err
	}

	if v, ok := c.Get(key); ok {
		return v, nil
	}

	c.mu.Lock()
	if e, ok := c.items[key]; ok {
		if time.Now().Before(e.expiresAt) {
			c.mu.Unlock()
			return e.val, nil
		}
		delete(c.items, key)
	}

	inFlight, exists := c.inflight[key]
	if !exists {
		inFlight = &call[V]{done: make(chan struct{})}
		c.inflight[key] = inFlight
		c.mu.Unlock()

		loadCtx := context.WithoutCancel(ctx)
		go func() {
			defer func() {
				if r := recover(); r != nil {
					inFlight.err = fmt.Errorf("ttlcache: loader panic: %v", r)
				}

				c.mu.Lock()
				if cur, ok := c.inflight[key]; ok && cur == inFlight {
					delete(c.inflight, key)
				}
				if inFlight.err == nil && ttl > 0 {
					c.items[key] = entry[V]{
						val:       inFlight.val,
						expiresAt: time.Now().Add(ttl),
					}
				}
				c.mu.Unlock()

				close(inFlight.done)
			}()

			inFlight.val, inFlight.err = loader(loadCtx)
		}()
	} else {
		c.mu.Unlock()
	}

	select {
	case <-inFlight.done:
		return inFlight.val, inFlight.err
	case <-ctx.Done():
		var zero V
		return zero, ctx.Err()
	}
}
