/**
 * LRU Cache for proof results.
 *
 * Provides an LRU (Least Recently Used) cache with configurable capacity.
 */

#ifndef CACHE_H
#define CACHE_H

#include <stdint.h>
#include <stdbool.h>
#include <time.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct CacheEntry CacheEntry;
typedef struct CacheStats CacheStats;
typedef struct LRUCache LRUCache;

/** A cached proof result entry */
struct CacheEntry {
    char* key;              /* SHA256(IR) */
    bool success;           /* Proof succeeded */
    char* timestamp;        /* When cached */
    int64_t duration;       /* Original proof duration in ms */
    char* proof_hash;       /* Hash of generated proof code */
    int hits;               /* Cache hit count */
};

/** Cache performance statistics */
struct CacheStats {
    int64_t hits;
    int64_t misses;
    int64_t evictions;
    int64_t total_saved_ms;  /* Total time saved from cache hits */
};

/** LRU Cache structure (opaque) */
struct LRUCache {
    int capacity;
    int size;
    CacheEntry** entries;   /* Array of entries */
    char** order;           /* LRU order, index 0 = most recent */
    int order_count;
    CacheStats stats;
};

/**
 * Create a new cache entry.
 * @param key Cache key.
 * @param success Whether proof succeeded.
 * @param duration Proof duration in ms.
 * @return New entry (caller must free with cache_entry_free).
 */
CacheEntry* cache_entry_new(const char* key, bool success, int64_t duration);

/**
 * Free a cache entry.
 * @param entry Entry to free (may be NULL).
 */
void cache_entry_free(CacheEntry* entry);

/**
 * Create a new LRU cache.
 * @param capacity Maximum number of entries (0 defaults to 100).
 * @return New cache (caller must free with cache_free).
 */
LRUCache* cache_new(int capacity);

/**
 * Free a cache.
 * @param cache Cache to free (may be NULL).
 */
void cache_free(LRUCache* cache);

/**
 * Get the capacity of the cache.
 * @param cache Cache to query.
 * @return Capacity.
 */
int cache_capacity(const LRUCache* cache);

/**
 * Get an entry from the cache.
 * @param cache Cache to search.
 * @param key Key to look up.
 * @return Entry pointer (owned by cache), or NULL if not found.
 */
CacheEntry* cache_get(LRUCache* cache, const char* key);

/**
 * Check if a key exists without updating LRU order.
 * @param cache Cache to search.
 * @param key Key to check.
 * @return true if exists.
 */
bool cache_contains(const LRUCache* cache, const char* key);

/**
 * Put an entry in the cache.
 * @param cache Cache to add to.
 * @param entry Entry to add (will be copied).
 */
void cache_put(LRUCache* cache, const CacheEntry* entry);

/**
 * Remove an entry from the cache.
 * @param cache Cache to remove from.
 * @param key Key to remove.
 * @return true if removed, false if not found.
 */
bool cache_remove(LRUCache* cache, const char* key);

/**
 * Clear all entries from the cache.
 * @param cache Cache to clear.
 */
void cache_clear(LRUCache* cache);

/**
 * Get the number of entries in the cache.
 * @param cache Cache to query.
 * @return Number of entries.
 */
int cache_size(const LRUCache* cache);

/**
 * Get cache statistics.
 * @param cache Cache to query.
 * @return Pointer to stats (owned by cache).
 */
const CacheStats* cache_stats(const LRUCache* cache);

/**
 * Get the cache hit rate (0.0 to 1.0).
 * @param cache Cache to query.
 * @return Hit rate.
 */
double cache_hit_rate(const LRUCache* cache);

/**
 * Compute a cache key from IR JSON.
 * @param ir_json JSON string.
 * @param len Length of JSON string.
 * @return SHA256 hex string (caller must free), or NULL on error.
 */
char* cache_compute_key(const char* ir_json, size_t len);

#ifdef __cplusplus
}
#endif

#endif /* CACHE_H */
