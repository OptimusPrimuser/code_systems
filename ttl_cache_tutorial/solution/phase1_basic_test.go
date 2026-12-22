package ttlcache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPhase1_SetGetOverwriteDelete(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	if v, ok := c.Get("missing"); ok || v != "" {
		t.Fatalf("expected miss for unknown key, got (%q, %v)", v, ok)
	}
	if got := c.Len(); got != 0 {
		t.Fatalf("expected len 0, got %d", got)
	}

	c.Set("k1", "v1", time.Second)
	if v, ok := c.Get("k1"); !ok || v != "v1" {
		t.Fatalf("expected (v1, true), got (%q, %v)", v, ok)
	}
	if got := c.Len(); got != 1 {
		t.Fatalf("expected len 1, got %d", got)
	}

	c.Set("k1", "v2", 2*time.Second)
	if v, ok := c.Get("k1"); !ok || v != "v2" {
		t.Fatalf("expected overwritten (v2, true), got (%q, %v)", v, ok)
	}
	if got := c.Len(); got != 1 {
		t.Fatalf("expected len 1 after overwrite, got %d", got)
	}

	c.Delete("k1")
	if v, ok := c.Get("k1"); ok || v != "" {
		t.Fatalf("expected miss after delete, got (%q, %v)", v, ok)
	}
	if got := c.Len(); got != 0 {
		t.Fatalf("expected len 0 after delete, got %d", got)
	}
}

func TestPhase1_TTLExpiryAndLazyEviction(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	c.Set("short", 42, 40*time.Millisecond)
	c.Set("long", 99, time.Second)

	if v, ok := c.Get("short"); !ok || v != 42 {
		t.Fatalf("expected immediate hit (42, true), got (%d, %v)", v, ok)
	}

	time.Sleep(80 * time.Millisecond)

	if got := c.Len(); got != 1 {
		t.Fatalf("expected len 1 after short key expired, got %d", got)
	}
	if v, ok := c.Get("short"); ok || v != 0 {
		t.Fatalf("expected expired key miss, got (%d, %v)", v, ok)
	}
	if v, ok := c.Get("long"); !ok || v != 99 {
		t.Fatalf("expected long key hit (99, true), got (%d, %v)", v, ok)
	}
}

func TestPhase1_NonPositiveTTL(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	c.Set("zero", "nope", 0)
	if _, ok := c.Get("zero"); ok {
		t.Fatalf("expected key with ttl=0 not to be stored")
	}

	c.Set("neg", "nope", -time.Second)
	if _, ok := c.Get("neg"); ok {
		t.Fatalf("expected key with negative ttl not to be stored")
	}

	c.Set("existing", "val", time.Second)
	c.Set("existing", "gone", 0)
	if _, ok := c.Get("existing"); ok {
		t.Fatalf("expected existing key to be removed when overwritten with ttl<=0")
	}
}

func TestPhase1_ConcurrentReadWrite(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	const workers = 16
	const iters = 200
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				key := fmt.Sprintf("k-%d", i%16)
				switch (id + i) % 4 {
				case 0:
					c.Set(key, i, 50*time.Millisecond)
				case 1:
					_, _ = c.Get(key)
				case 2:
					c.Delete(key)
				case 3:
					_ = c.Len()
				}
			}
		}(w)
	}

	wg.Wait()
}
