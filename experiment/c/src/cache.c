/**
 * LRU Cache implementation for proof results.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <time.h>
#include "../include/cache.h"

/* Include SHA256 implementation from audit.c - we'll use the same approach */
#include <stdint.h>

/* SHA256 constants */
static const uint32_t K_SHA[64] = {
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5,
    0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3,
    0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc,
    0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
    0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13,
    0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3,
    0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5,
    0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208,
    0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2
};

#define ROTR_SHA(x, n) (((x) >> (n)) | ((x) << (32 - (n))))
#define CH_SHA(x, y, z) (((x) & (y)) ^ (~(x) & (z)))
#define MAJ_SHA(x, y, z) (((x) & (y)) ^ ((x) & (z)) ^ ((y) & (z)))
#define EP0_SHA(x) (ROTR_SHA(x, 2) ^ ROTR_SHA(x, 13) ^ ROTR_SHA(x, 22))
#define EP1_SHA(x) (ROTR_SHA(x, 6) ^ ROTR_SHA(x, 11) ^ ROTR_SHA(x, 25))
#define SIG0_SHA(x) (ROTR_SHA(x, 7) ^ ROTR_SHA(x, 18) ^ ((x) >> 3))
#define SIG1_SHA(x) (ROTR_SHA(x, 17) ^ ROTR_SHA(x, 19) ^ ((x) >> 10))

static void sha256_transform_cache(uint32_t state[8], const uint8_t data[64]) {
    uint32_t a, b, c, d, e, f, g, h, t1, t2, m[64];
    int i;

    for (i = 0; i < 16; i++) {
        m[i] = ((uint32_t)data[i * 4] << 24) |
               ((uint32_t)data[i * 4 + 1] << 16) |
               ((uint32_t)data[i * 4 + 2] << 8) |
               ((uint32_t)data[i * 4 + 3]);
    }
    for (; i < 64; i++) {
        m[i] = SIG1_SHA(m[i - 2]) + m[i - 7] + SIG0_SHA(m[i - 15]) + m[i - 16];
    }

    a = state[0]; b = state[1]; c = state[2]; d = state[3];
    e = state[4]; f = state[5]; g = state[6]; h = state[7];

    for (i = 0; i < 64; i++) {
        t1 = h + EP1_SHA(e) + CH_SHA(e, f, g) + K_SHA[i] + m[i];
        t2 = EP0_SHA(a) + MAJ_SHA(a, b, c);
        h = g; g = f; f = e; e = d + t1;
        d = c; c = b; b = a; a = t1 + t2;
    }

    state[0] += a; state[1] += b; state[2] += c; state[3] += d;
    state[4] += e; state[5] += f; state[6] += g; state[7] += h;
}

static char* sha256_hex_cache(const uint8_t* data, size_t len) {
    uint32_t state[8] = {
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
        0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19
    };

    uint8_t block[64];
    size_t i, remaining = len;
    const uint8_t* ptr = data;

    while (remaining >= 64) {
        sha256_transform_cache(state, ptr);
        ptr += 64;
        remaining -= 64;
    }

    memset(block, 0, 64);
    memcpy(block, ptr, remaining);
    block[remaining] = 0x80;

    if (remaining >= 56) {
        sha256_transform_cache(state, block);
        memset(block, 0, 64);
    }

    uint64_t bits = len * 8;
    for (i = 0; i < 8; i++) {
        block[63 - i] = (uint8_t)(bits >> (i * 8));
    }
    sha256_transform_cache(state, block);

    char* hex = (char*)malloc(65);
    if (!hex) return NULL;

    for (i = 0; i < 8; i++) {
        sprintf(hex + i * 8, "%08x", state[i]);
    }
    hex[64] = '\0';

    return hex;
}

/* Helper to duplicate string */
static char* str_dup_cache(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) {
        memcpy(dup, s, len + 1);
    }
    return dup;
}

/* Get current timestamp */
static char* get_timestamp_cache(void) {
    char* ts = (char*)malloc(32);
    if (!ts) return NULL;
    time_t now = time(NULL);
    sprintf(ts, "%ldZ", (long)now);
    return ts;
}

CacheEntry* cache_entry_new(const char* key, bool success, int64_t duration) {
    CacheEntry* entry = (CacheEntry*)calloc(1, sizeof(CacheEntry));
    if (!entry) return NULL;

    entry->key = str_dup_cache(key);
    entry->success = success;
    entry->timestamp = get_timestamp_cache();
    entry->duration = duration;
    entry->proof_hash = NULL;
    entry->hits = 0;

    return entry;
}

void cache_entry_free(CacheEntry* entry) {
    if (!entry) return;
    free(entry->key);
    free(entry->timestamp);
    free(entry->proof_hash);
    free(entry);
}

static CacheEntry* cache_entry_clone(const CacheEntry* entry) {
    if (!entry) return NULL;

    CacheEntry* clone = (CacheEntry*)calloc(1, sizeof(CacheEntry));
    if (!clone) return NULL;

    clone->key = str_dup_cache(entry->key);
    clone->success = entry->success;
    clone->timestamp = str_dup_cache(entry->timestamp);
    clone->duration = entry->duration;
    clone->proof_hash = str_dup_cache(entry->proof_hash);
    clone->hits = entry->hits;

    return clone;
}

LRUCache* cache_new(int capacity) {
    LRUCache* cache = (LRUCache*)calloc(1, sizeof(LRUCache));
    if (!cache) return NULL;

    cache->capacity = capacity > 0 ? capacity : 100;
    cache->size = 0;
    cache->entries = (CacheEntry**)calloc(cache->capacity, sizeof(CacheEntry*));
    cache->order = (char**)calloc(cache->capacity, sizeof(char*));
    cache->order_count = 0;

    if (!cache->entries || !cache->order) {
        free(cache->entries);
        free(cache->order);
        free(cache);
        return NULL;
    }

    memset(&cache->stats, 0, sizeof(CacheStats));

    return cache;
}

void cache_free(LRUCache* cache) {
    if (!cache) return;

    for (int i = 0; i < cache->capacity; i++) {
        if (cache->entries[i]) {
            cache_entry_free(cache->entries[i]);
        }
    }
    free(cache->entries);

    for (int i = 0; i < cache->order_count; i++) {
        free(cache->order[i]);
    }
    free(cache->order);

    free(cache);
}

int cache_capacity(const LRUCache* cache) {
    return cache ? cache->capacity : 0;
}

/* Find index of key in entries array, or -1 if not found */
static int find_entry_index(const LRUCache* cache, const char* key) {
    if (!cache || !key) return -1;

    for (int i = 0; i < cache->capacity; i++) {
        if (cache->entries[i] && cache->entries[i]->key) {
            if (strcmp(cache->entries[i]->key, key) == 0) {
                return i;
            }
        }
    }
    return -1;
}

/* Find index of key in order array */
static int find_order_index(const LRUCache* cache, const char* key) {
    if (!cache || !key) return -1;

    for (int i = 0; i < cache->order_count; i++) {
        if (cache->order[i] && strcmp(cache->order[i], key) == 0) {
            return i;
        }
    }
    return -1;
}

/* Move key to front of order */
static void move_to_front(LRUCache* cache, const char* key) {
    int idx = find_order_index(cache, key);
    if (idx < 0) return;

    char* k = cache->order[idx];

    /* Shift elements */
    for (int i = idx; i > 0; i--) {
        cache->order[i] = cache->order[i - 1];
    }
    cache->order[0] = k;
}

/* Evict the least recently used entry */
static void evict_oldest(LRUCache* cache) {
    if (cache->order_count == 0) return;

    /* Get oldest key (last in order) */
    char* oldest_key = cache->order[cache->order_count - 1];

    /* Find and remove entry */
    int entry_idx = find_entry_index(cache, oldest_key);
    if (entry_idx >= 0) {
        cache_entry_free(cache->entries[entry_idx]);
        cache->entries[entry_idx] = NULL;
        cache->size--;
        cache->stats.evictions++;
    }

    /* Remove from order */
    free(cache->order[cache->order_count - 1]);
    cache->order_count--;
}

CacheEntry* cache_get(LRUCache* cache, const char* key) {
    if (!cache || !key) {
        if (cache) cache->stats.misses++;
        return NULL;
    }

    int idx = find_entry_index(cache, key);
    if (idx < 0) {
        cache->stats.misses++;
        return NULL;
    }

    CacheEntry* entry = cache->entries[idx];

    /* Move to front */
    move_to_front(cache, key);

    /* Update stats */
    entry->hits++;
    cache->stats.hits++;
    cache->stats.total_saved_ms += entry->duration;

    return entry;
}

bool cache_contains(const LRUCache* cache, const char* key) {
    return find_entry_index(cache, key) >= 0;
}

void cache_put(LRUCache* cache, const CacheEntry* entry) {
    if (!cache || !entry || !entry->key || entry->key[0] == '\0') {
        return;
    }

    const char* key = entry->key;

    /* Check if already exists */
    int existing_idx = find_entry_index(cache, key);
    if (existing_idx >= 0) {
        /* Update existing */
        cache_entry_free(cache->entries[existing_idx]);
        cache->entries[existing_idx] = cache_entry_clone(entry);
        move_to_front(cache, key);
        return;
    }

    /* Evict if at capacity */
    if (cache->size >= cache->capacity) {
        evict_oldest(cache);
    }

    /* Find empty slot */
    int slot = -1;
    for (int i = 0; i < cache->capacity; i++) {
        if (cache->entries[i] == NULL) {
            slot = i;
            break;
        }
    }

    if (slot < 0) return; /* Should not happen */

    /* Add entry */
    cache->entries[slot] = cache_entry_clone(entry);
    cache->size++;

    /* Add to front of order */
    for (int i = cache->order_count; i > 0; i--) {
        cache->order[i] = cache->order[i - 1];
    }
    cache->order[0] = str_dup_cache(key);
    cache->order_count++;
}

bool cache_remove(LRUCache* cache, const char* key) {
    if (!cache || !key) return false;

    int entry_idx = find_entry_index(cache, key);
    if (entry_idx < 0) return false;

    /* Free entry */
    cache_entry_free(cache->entries[entry_idx]);
    cache->entries[entry_idx] = NULL;
    cache->size--;

    /* Remove from order */
    int order_idx = find_order_index(cache, key);
    if (order_idx >= 0) {
        free(cache->order[order_idx]);
        for (int i = order_idx; i < cache->order_count - 1; i++) {
            cache->order[i] = cache->order[i + 1];
        }
        cache->order_count--;
    }

    return true;
}

void cache_clear(LRUCache* cache) {
    if (!cache) return;

    for (int i = 0; i < cache->capacity; i++) {
        if (cache->entries[i]) {
            cache_entry_free(cache->entries[i]);
            cache->entries[i] = NULL;
        }
    }

    for (int i = 0; i < cache->order_count; i++) {
        free(cache->order[i]);
    }
    cache->order_count = 0;
    cache->size = 0;
}

int cache_size(const LRUCache* cache) {
    return cache ? cache->size : 0;
}

const CacheStats* cache_stats(const LRUCache* cache) {
    return cache ? &cache->stats : NULL;
}

double cache_hit_rate(const LRUCache* cache) {
    if (!cache) return 0.0;

    int64_t total = cache->stats.hits + cache->stats.misses;
    if (total == 0) return 0.0;

    return (double)cache->stats.hits / (double)total;
}

char* cache_compute_key(const char* ir_json, size_t len) {
    if (!ir_json) return NULL;
    return sha256_hex_cache((const uint8_t*)ir_json, len);
}
