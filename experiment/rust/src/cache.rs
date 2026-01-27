//! LRU cache for proof results.
//!
//! Provides an LRU (Least Recently Used) cache with configurable capacity.

use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::time::{SystemTime, UNIX_EPOCH};

/// Entry represents a cached proof result.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Entry {
    pub key: String,
    pub success: bool,
    pub timestamp: String,
    pub duration: i64,
    pub proof_hash: String,
    pub hits: i32,
}

impl Entry {
    /// Create a new cache entry.
    pub fn new(key: &str, success: bool, duration: i64) -> Self {
        let timestamp = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| format!("{}Z", d.as_secs()))
            .unwrap_or_default();

        Entry {
            key: key.to_string(),
            success,
            timestamp,
            duration,
            proof_hash: String::new(),
            hits: 0,
        }
    }
}

/// Stats tracks cache performance.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Stats {
    pub hits: i64,
    pub misses: i64,
    pub evictions: i64,
    pub total_saved_ms: i64,
}

/// LRU Cache for proof results.
pub struct Cache {
    capacity: usize,
    items: HashMap<String, usize>,  // key -> index in entries
    entries: Vec<Option<Entry>>,    // storage
    order: Vec<String>,             // LRU order, front = most recent
    stats: Stats,
}

impl Cache {
    /// Create a new LRU cache with the given capacity.
    pub fn new(capacity: usize) -> Self {
        let cap = if capacity == 0 { 100 } else { capacity };
        Cache {
            capacity: cap,
            items: HashMap::new(),
            entries: Vec::new(),
            order: Vec::new(),
            stats: Stats::default(),
        }
    }

    /// Get the capacity of the cache.
    pub fn capacity(&self) -> usize {
        self.capacity
    }

    /// Get an entry from the cache.
    /// Returns None if not found.
    pub fn get(&mut self, key: &str) -> Option<&Entry> {
        if let Some(&idx) = self.items.get(key) {
            // Move to front (most recently used)
            self.move_to_front(key);

            if let Some(ref mut entry) = self.entries[idx] {
                entry.hits += 1;
                self.stats.hits += 1;
                self.stats.total_saved_ms += entry.duration;
                return Some(entry);
            }
        }
        self.stats.misses += 1;
        None
    }

    /// Check if a key exists without updating LRU order.
    pub fn contains(&self, key: &str) -> bool {
        self.items.contains_key(key)
    }

    /// Put an entry in the cache.
    pub fn put(&mut self, entry: Entry) {
        if entry.key.is_empty() {
            return;
        }

        let key = entry.key.clone();

        // Check if already exists
        if let Some(&idx) = self.items.get(&key) {
            // Update existing
            self.entries[idx] = Some(entry);
            self.move_to_front(&key);
            return;
        }

        // Evict if at capacity
        if self.order.len() >= self.capacity {
            self.evict_oldest();
        }

        // Add new entry
        let idx = self.entries.len();
        self.entries.push(Some(entry));
        self.items.insert(key.clone(), idx);
        self.order.insert(0, key);
    }

    /// Move a key to the front of the LRU order.
    fn move_to_front(&mut self, key: &str) {
        if let Some(pos) = self.order.iter().position(|k| k == key) {
            let k = self.order.remove(pos);
            self.order.insert(0, k);
        }
    }

    /// Evict the oldest (least recently used) entry.
    fn evict_oldest(&mut self) {
        if let Some(key) = self.order.pop() {
            if let Some(idx) = self.items.remove(&key) {
                self.entries[idx] = None;
                self.stats.evictions += 1;
            }
        }
    }

    /// Remove an entry from the cache.
    pub fn remove(&mut self, key: &str) -> bool {
        if let Some(idx) = self.items.remove(key) {
            self.entries[idx] = None;
            self.order.retain(|k| k != key);
            return true;
        }
        false
    }

    /// Clear all entries from the cache.
    pub fn clear(&mut self) {
        self.items.clear();
        self.entries.clear();
        self.order.clear();
    }

    /// Get the number of entries in the cache.
    pub fn size(&self) -> usize {
        self.items.len()
    }

    /// Get cache statistics.
    pub fn stats(&self) -> &Stats {
        &self.stats
    }

    /// Get the cache hit rate (0.0 to 1.0).
    pub fn hit_rate(&self) -> f64 {
        let total = self.stats.hits + self.stats.misses;
        if total == 0 {
            0.0
        } else {
            self.stats.hits as f64 / total as f64
        }
    }
}

/// Compute a cache key from IR JSON bytes.
pub fn compute_key(ir_json: &[u8]) -> String {
    let mut hasher = Sha256::new();
    hasher.update(ir_json);
    hex::encode(hasher.finalize())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_new_cache_empty() {
        let cache = Cache::new(10);
        assert_eq!(cache.size(), 0);
    }

    #[test]
    fn test_default_capacity() {
        let cache = Cache::new(0);
        assert_eq!(cache.capacity(), 100);
    }

    #[test]
    fn test_put_and_get() {
        let mut cache = Cache::new(10);
        let entry = Entry::new("key1", true, 100);
        cache.put(entry);

        let result = cache.get("key1");
        assert!(result.is_some());
        let e = result.unwrap();
        assert_eq!(e.key, "key1");
        assert!(e.success);
        assert_eq!(e.duration, 100);
    }

    #[test]
    fn test_get_miss() {
        let mut cache = Cache::new(10);
        assert!(cache.get("nonexistent").is_none());
    }

    #[test]
    fn test_lru_eviction() {
        let mut cache = Cache::new(3);
        cache.put(Entry::new("key1", true, 100));
        cache.put(Entry::new("key2", true, 100));
        cache.put(Entry::new("key3", true, 100));
        cache.put(Entry::new("key4", true, 100));

        assert!(!cache.contains("key1"));
        assert!(cache.contains("key2"));
        assert!(cache.contains("key3"));
        assert!(cache.contains("key4"));
    }

    #[test]
    fn test_lru_access_updates_order() {
        let mut cache = Cache::new(3);
        cache.put(Entry::new("key1", true, 100));
        cache.put(Entry::new("key2", true, 100));
        cache.put(Entry::new("key3", true, 100));

        // Access key1, making it most recently used
        let _ = cache.get("key1");

        // key4 should evict key2 (now oldest)
        cache.put(Entry::new("key4", true, 100));

        assert!(cache.contains("key1"));
        assert!(!cache.contains("key2"));
        assert!(cache.contains("key3"));
        assert!(cache.contains("key4"));
    }

    #[test]
    fn test_update_existing() {
        let mut cache = Cache::new(10);
        cache.put(Entry::new("key1", true, 100));
        cache.put(Entry::new("key1", false, 200));

        assert_eq!(cache.size(), 1);
        let result = cache.get("key1");
        assert!(result.is_some());
        assert!(!result.unwrap().success);
    }

    #[test]
    fn test_remove() {
        let mut cache = Cache::new(10);
        cache.put(Entry::new("key1", true, 100));
        cache.put(Entry::new("key2", true, 100));

        assert!(cache.remove("key1"));
        assert_eq!(cache.size(), 1);
        assert!(!cache.contains("key1"));
        assert!(cache.contains("key2"));
    }

    #[test]
    fn test_remove_nonexistent() {
        let mut cache = Cache::new(10);
        assert!(!cache.remove("nonexistent"));
    }

    #[test]
    fn test_clear() {
        let mut cache = Cache::new(10);
        cache.put(Entry::new("key1", true, 100));
        cache.put(Entry::new("key2", true, 100));
        cache.clear();
        assert_eq!(cache.size(), 0);
    }

    #[test]
    fn test_empty_key_ignored() {
        let mut cache = Cache::new(10);
        cache.put(Entry::new("", true, 100));
        assert_eq!(cache.size(), 0);
    }

    #[test]
    fn test_compute_key() {
        let key = compute_key(b"test data");
        assert_eq!(key.len(), 64); // SHA256 hex
    }

    #[test]
    fn test_stats() {
        let mut cache = Cache::new(10);
        cache.put(Entry::new("key1", true, 100));

        // Miss
        let _ = cache.get("nonexistent");
        assert_eq!(cache.stats().misses, 1);

        // Hit
        let _ = cache.get("key1");
        assert_eq!(cache.stats().hits, 1);
        assert_eq!(cache.stats().total_saved_ms, 100);
    }
}
