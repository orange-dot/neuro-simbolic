package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLRUCache(t *testing.T) {
	c := New(3)

	// Add entries
	c.Put(&Entry{Key: "a", Success: true, Duration: 100})
	c.Put(&Entry{Key: "b", Success: true, Duration: 200})
	c.Put(&Entry{Key: "c", Success: false, Duration: 300})

	if c.Size() != 3 {
		t.Errorf("expected size 3, got %d", c.Size())
	}

	// Access 'a' to make it most recently used
	entry := c.Get("a")
	if entry == nil {
		t.Error("expected to find 'a'")
	}
	if !entry.Success {
		t.Error("expected 'a' to be successful")
	}

	// Add 'd', should evict 'b' (least recently used)
	c.Put(&Entry{Key: "d", Success: true, Duration: 400})

	if c.Get("b") != nil {
		t.Error("'b' should have been evicted")
	}
	if c.Get("a") == nil {
		t.Error("'a' should still exist")
	}
	if c.Get("d") == nil {
		t.Error("'d' should exist")
	}
}

func TestCacheStats(t *testing.T) {
	c := New(10)

	c.Put(&Entry{Key: "a", Success: true, Duration: 100})

	// Hit
	c.Get("a")
	c.Get("a")

	// Miss
	c.Get("nonexistent")

	stats := c.Stats()
	if stats.Hits != 2 {
		t.Errorf("expected 2 hits, got %d", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("expected 1 miss, got %d", stats.Misses)
	}
}

func TestCacheHitRate(t *testing.T) {
	c := New(10)
	c.Put(&Entry{Key: "a", Success: true, Duration: 100})

	// 3 hits, 1 miss = 75% hit rate
	c.Get("a")
	c.Get("a")
	c.Get("a")
	c.Get("nonexistent")

	hitRate := c.HitRate()
	if hitRate != 0.75 {
		t.Errorf("expected hit rate 0.75, got %f", hitRate)
	}
}

func TestComputeKey(t *testing.T) {
	ir1 := []byte(`{"spec": {"name": "test"}}`)
	ir2 := []byte(`{"spec": {"name": "test"}}`)
	ir3 := []byte(`{"spec": {"name": "different"}}`)

	key1 := ComputeKey(ir1)
	key2 := ComputeKey(ir2)
	key3 := ComputeKey(ir3)

	if key1 != key2 {
		t.Error("identical IR should produce same key")
	}
	if key1 == key3 {
		t.Error("different IR should produce different key")
	}
	if len(key1) != 64 { // SHA256 hex = 64 chars
		t.Errorf("expected key length 64, got %d", len(key1))
	}
}

func TestPersistentCache(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "cache_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cachePath := filepath.Join(tmpDir, "test_cache.json")

	// Create and populate cache
	pc, err := NewPersistent(10, cachePath)
	if err != nil {
		t.Fatalf("failed to create persistent cache: %v", err)
	}

	pc.Put(&Entry{Key: "a", Success: true, Duration: 100, Timestamp: time.Now()})
	pc.Put(&Entry{Key: "b", Success: false, Duration: 200, Timestamp: time.Now()})

	// Save
	if err := pc.Save(); err != nil {
		t.Fatalf("failed to save cache: %v", err)
	}

	// Create new cache and load
	pc2, err := NewPersistent(10, cachePath)
	if err != nil {
		t.Fatalf("failed to create second cache: %v", err)
	}

	if pc2.Size() != 2 {
		t.Errorf("expected 2 entries after load, got %d", pc2.Size())
	}

	entry := pc2.Get("a")
	if entry == nil {
		t.Error("expected to find 'a' after load")
	}
	if !entry.Success {
		t.Error("expected 'a' to be successful after load")
	}
}

func TestCacheClear(t *testing.T) {
	c := New(10)
	c.Put(&Entry{Key: "a", Success: true})
	c.Put(&Entry{Key: "b", Success: true})

	c.Clear()

	if c.Size() != 0 {
		t.Errorf("expected size 0 after clear, got %d", c.Size())
	}
	if c.Get("a") != nil {
		t.Error("expected nil after clear")
	}
}

func TestCacheRemove(t *testing.T) {
	c := New(10)
	c.Put(&Entry{Key: "a", Success: true})
	c.Put(&Entry{Key: "b", Success: true})

	removed := c.Remove("a")
	if !removed {
		t.Error("expected remove to return true")
	}
	if c.Get("a") != nil {
		t.Error("expected nil after remove")
	}
	if c.Get("b") == nil {
		t.Error("'b' should still exist")
	}

	removed = c.Remove("nonexistent")
	if removed {
		t.Error("expected remove to return false for nonexistent key")
	}
}
