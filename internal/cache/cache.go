// Package cache provides LRU caching for proof results.
package cache

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry represents a cached proof result.
type Entry struct {
	Key       string    `json:"key"`        // SHA256(IR)
	Success   bool      `json:"success"`    // Proof succeeded
	Timestamp time.Time `json:"timestamp"`  // When cached
	Duration  int64     `json:"duration"`   // Original proof duration in ms
	ProofHash string    `json:"proof_hash"` // Hash of generated proof code
	Hits      int       `json:"hits"`       // Cache hit count
}

// Cache is an LRU cache for proof results.
type Cache struct {
	mu       sync.RWMutex
	capacity int
	items    map[string]*list.Element
	order    *list.List // front = most recently used
	stats    Stats
}

// Stats tracks cache performance.
type Stats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	Evictions  int64 `json:"evictions"`
	TotalSaved int64 `json:"total_saved_ms"` // Total time saved from cache hits
}

// New creates a new LRU cache with the given capacity.
func New(capacity int) *Cache {
	if capacity <= 0 {
		capacity = 100
	}
	return &Cache{
		capacity: capacity,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}
}

// ComputeKey computes the cache key for an IR document.
func ComputeKey(irJSON []byte) string {
	hash := sha256.Sum256(irJSON)
	return hex.EncodeToString(hash[:])
}

// Get retrieves an entry from the cache.
// Returns nil if not found.
func (c *Cache) Get(key string) *Entry {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		return nil
	}

	// Move to front (most recently used)
	c.order.MoveToFront(elem)
	entry := elem.Value.(*Entry)
	entry.Hits++
	c.stats.Hits++
	c.stats.TotalSaved += entry.Duration

	return entry
}

// Put adds or updates an entry in the cache.
func (c *Cache) Put(entry *Entry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry == nil || entry.Key == "" {
		return
	}

	// Check if already exists
	if elem, ok := c.items[entry.Key]; ok {
		c.order.MoveToFront(elem)
		elem.Value = entry
		return
	}

	// Evict if at capacity
	if c.order.Len() >= c.capacity {
		c.evictOldest()
	}

	// Add new entry
	elem := c.order.PushFront(entry)
	c.items[entry.Key] = elem
}

// evictOldest removes the least recently used entry.
func (c *Cache) evictOldest() {
	elem := c.order.Back()
	if elem != nil {
		entry := elem.Value.(*Entry)
		delete(c.items, entry.Key)
		c.order.Remove(elem)
		c.stats.Evictions++
	}
}

// Remove removes an entry from the cache.
func (c *Cache) Remove(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		return false
	}

	delete(c.items, key)
	c.order.Remove(elem)
	return true
}

// Clear removes all entries from the cache.
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.order = list.New()
}

// Size returns the number of entries in the cache.
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.order.Len()
}

// Stats returns cache statistics.
func (c *Cache) Stats() Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.stats
}

// HitRate returns the cache hit rate (0.0 to 1.0).
func (c *Cache) HitRate() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	total := c.stats.Hits + c.stats.Misses
	if total == 0 {
		return 0.0
	}
	return float64(c.stats.Hits) / float64(total)
}

// PersistentCache extends Cache with file persistence.
type PersistentCache struct {
	*Cache
	filepath string
}

// NewPersistent creates a cache that persists to disk.
func NewPersistent(capacity int, filepath string) (*PersistentCache, error) {
	pc := &PersistentCache{
		Cache:    New(capacity),
		filepath: filepath,
	}

	// Try to load existing cache
	if err := pc.Load(); err != nil && !os.IsNotExist(err) {
		// Log but don't fail - start with empty cache
	}

	return pc, nil
}

// persistedState represents the JSON structure for persisted cache.
type persistedState struct {
	Entries []*Entry `json:"entries"`
	Stats   Stats    `json:"stats"`
}

// Save persists the cache to disk.
func (pc *PersistentCache) Save() error {
	pc.mu.RLock()
	defer pc.mu.RUnlock()

	// Collect all entries in LRU order (most recent first)
	entries := make([]*Entry, 0, pc.order.Len())
	for elem := pc.order.Front(); elem != nil; elem = elem.Next() {
		entries = append(entries, elem.Value.(*Entry))
	}

	state := persistedState{
		Entries: entries,
		Stats:   pc.stats,
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(pc.filepath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Atomic write
	tmpPath := pc.filepath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, pc.filepath)
}

// Load restores the cache from disk.
func (pc *PersistentCache) Load() error {
	data, err := os.ReadFile(pc.filepath)
	if err != nil {
		return err
	}

	var state persistedState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}

	pc.mu.Lock()
	defer pc.mu.Unlock()

	// Clear existing
	pc.items = make(map[string]*list.Element)
	pc.order = list.New()
	pc.stats = state.Stats

	// Restore entries (reverse order to maintain LRU)
	for i := len(state.Entries) - 1; i >= 0; i-- {
		entry := state.Entries[i]
		if len(pc.items) >= pc.capacity {
			break
		}
		elem := pc.order.PushFront(entry)
		pc.items[entry.Key] = elem
	}

	return nil
}
