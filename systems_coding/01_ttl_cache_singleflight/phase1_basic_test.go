package ttlcache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPhase1_BasicSetGetDeleteLen(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	if _, ok := c.Get("missing"); ok {
		t.Fatalf("expected missing key to return false")
	}
	if got := c.Len(); got != 0 {
		t.Fatalf("expected empty cache len=0, got %d", got)
	}

	c.Set("a", 1, time.Second)
	c.Set("b", 2, time.Second)
	if got := c.Len(); got != 2 {
		t.Fatalf("expected len=2, got %d", got)
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected (1, true), got (%v, %v)", v, ok)
	}

	c.Delete("a")
	if _, ok := c.Get("a"); ok {
		t.Fatalf("expected deleted key 'a' to return false")
	}
	if got := c.Len(); got != 1 {
		t.Fatalf("expected len=1 after delete, got %d", got)
	}

	// Deleting a missing key must be a safe no-op.
	c.Delete("does-not-exist")
}

func TestPhase1_OverwriteResetsValueAndTTL(t *testing.T) {
	c := New[string, string](0)
	defer c.Close()

	c.Set("k", "old", 30*time.Millisecond)
	time.Sleep(15 * time.Millisecond)
	c.Set("k", "new", 120*time.Millisecond)

	time.Sleep(40 * time.Millisecond)
	v, ok := c.Get("k")
	if !ok || v != "new" {
		t.Fatalf("expected overwritten key to remain alive with 'new', got (%q, %v)", v, ok)
	}
}

func TestPhase1_LazyExpiryOnGet(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	c.Set("short", 42, 30*time.Millisecond)
	if v, ok := c.Get("short"); !ok || v != 42 {
		t.Fatalf("expected (42, true), got (%v, %v)", v, ok)
	}

	time.Sleep(50 * time.Millisecond)
	if _, ok := c.Get("short"); ok {
		t.Fatalf("expected key 'short' to be expired on Get")
	}
}

func TestPhase1_ZeroOrNegativeTTLNotStored(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	c.Set("existing", 10, time.Second)
	c.Set("existing", 20, 0)
	if _, ok := c.Get("existing"); ok {
		t.Fatalf("expected Set with ttl=0 to remove existing key")
	}

	c.Set("zero", 1, 0)
	c.Set("neg", 2, -time.Second)
	if _, ok := c.Get("zero"); ok {
		t.Fatalf("expected ttl=0 key not to be stored")
	}
	if _, ok := c.Get("neg"); ok {
		t.Fatalf("expected negative ttl key not to be stored")
	}
	if got := c.Len(); got != 0 {
		t.Fatalf("expected len=0, got %d", got)
	}
}

func TestPhase1_ConcurrentReadWrite(t *testing.T) {
	c := New[string, int](0)
	defer c.Close()

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				key := fmt.Sprintf("k-%d", i%8)
				c.Set(key, id*1000+i, 200*time.Millisecond)
				_, _ = c.Get(key)
				if i%10 == 0 {
					c.Delete(key)
				}
				_ = c.Len()
			}
		}(g)
	}
	wg.Wait()

	c.Set("sentinel", 777, time.Second)
	if v, ok := c.Get("sentinel"); !ok || v != 777 {
		t.Fatalf("expected sentinel (777, true), got (%v, %v)", v, ok)
	}
}
