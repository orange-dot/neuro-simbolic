/**
 * Artifact storage implementation using JSON files.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <time.h>
#include <sys/stat.h>
#include <dirent.h>
#include "../include/store.h"

/* SHA256 implementation (same as in audit.c and cache.c) */
#include <stdint.h>

static const uint32_t K_SHA_STORE[64] = {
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

#define ROTR_S(x, n) (((x) >> (n)) | ((x) << (32 - (n))))
#define CH_S(x, y, z) (((x) & (y)) ^ (~(x) & (z)))
#define MAJ_S(x, y, z) (((x) & (y)) ^ ((x) & (z)) ^ ((y) & (z)))
#define EP0_S(x) (ROTR_S(x, 2) ^ ROTR_S(x, 13) ^ ROTR_S(x, 22))
#define EP1_S(x) (ROTR_S(x, 6) ^ ROTR_S(x, 11) ^ ROTR_S(x, 25))
#define SIG0_S(x) (ROTR_S(x, 7) ^ ROTR_S(x, 18) ^ ((x) >> 3))
#define SIG1_S(x) (ROTR_S(x, 17) ^ ROTR_S(x, 19) ^ ((x) >> 10))

static void sha256_transform_store(uint32_t state[8], const uint8_t data[64]) {
    uint32_t a, b, c, d, e, f, g, h, t1, t2, m[64];
    int i;

    for (i = 0; i < 16; i++) {
        m[i] = ((uint32_t)data[i * 4] << 24) |
               ((uint32_t)data[i * 4 + 1] << 16) |
               ((uint32_t)data[i * 4 + 2] << 8) |
               ((uint32_t)data[i * 4 + 3]);
    }
    for (; i < 64; i++) {
        m[i] = SIG1_S(m[i - 2]) + m[i - 7] + SIG0_S(m[i - 15]) + m[i - 16];
    }

    a = state[0]; b = state[1]; c = state[2]; d = state[3];
    e = state[4]; f = state[5]; g = state[6]; h = state[7];

    for (i = 0; i < 64; i++) {
        t1 = h + EP1_S(e) + CH_S(e, f, g) + K_SHA_STORE[i] + m[i];
        t2 = EP0_S(a) + MAJ_S(a, b, c);
        h = g; g = f; f = e; e = d + t1;
        d = c; c = b; b = a; a = t1 + t2;
    }

    state[0] += a; state[1] += b; state[2] += c; state[3] += d;
    state[4] += e; state[5] += f; state[6] += g; state[7] += h;
}

static char* sha256_first_8_bytes(const uint8_t* data, size_t len) {
    uint32_t state[8] = {
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
        0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19
    };

    uint8_t block[64];
    size_t i, remaining = len;
    const uint8_t* ptr = data;

    while (remaining >= 64) {
        sha256_transform_store(state, ptr);
        ptr += 64;
        remaining -= 64;
    }

    memset(block, 0, 64);
    memcpy(block, ptr, remaining);
    block[remaining] = 0x80;

    if (remaining >= 56) {
        sha256_transform_store(state, block);
        memset(block, 0, 64);
    }

    uint64_t bits = len * 8;
    for (i = 0; i < 8; i++) {
        block[63 - i] = (uint8_t)(bits >> (i * 8));
    }
    sha256_transform_store(state, block);

    /* Only return first 8 bytes (16 hex chars) */
    char* hex = (char*)malloc(17);
    if (!hex) return NULL;

    sprintf(hex, "%08x%08x", state[0], state[1]);
    hex[16] = '\0';

    return hex;
}

/* Helper to duplicate string */
static char* str_dup_store(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) {
        memcpy(dup, s, len + 1);
    }
    return dup;
}

MetricData* metric_data_new(void) {
    MetricData* data = (MetricData*)calloc(1, sizeof(MetricData));
    return data;
}

void metric_data_free(MetricData* data) {
    if (!data) return;
    if (data->additional) cJSON_Delete(data->additional);
    free(data);
}

Artifact* artifact_new(void) {
    Artifact* artifact = (Artifact*)calloc(1, sizeof(Artifact));
    return artifact;
}

void artifact_free(Artifact* artifact) {
    if (!artifact) return;
    free(artifact->id);
    free(artifact->spec_name);
    free(artifact->candidate_name);
    free(artifact->proof_name);
    free(artifact->timestamp);
    free(artifact->error_message);
    if (artifact->metrics) metric_data_free(artifact->metrics);
    free(artifact->ir_hash);
    free(artifact);
}

cJSON* artifact_to_json(const Artifact* artifact) {
    if (!artifact) return NULL;

    cJSON* json = cJSON_CreateObject();
    if (!json) return NULL;

    cJSON_AddStringToObject(json, "id", artifact->id ? artifact->id : "");
    cJSON_AddStringToObject(json, "spec_name", artifact->spec_name ? artifact->spec_name : "");
    cJSON_AddStringToObject(json, "candidate_name", artifact->candidate_name ? artifact->candidate_name : "");
    cJSON_AddStringToObject(json, "proof_name", artifact->proof_name ? artifact->proof_name : "");
    cJSON_AddBoolToObject(json, "success", artifact->success);
    cJSON_AddStringToObject(json, "timestamp", artifact->timestamp ? artifact->timestamp : "");
    cJSON_AddNumberToObject(json, "duration", (double)artifact->duration);

    if (artifact->error_message && artifact->error_message[0] != '\0') {
        cJSON_AddStringToObject(json, "error_message", artifact->error_message);
    }

    if (artifact->metrics) {
        cJSON* metrics = cJSON_CreateObject();
        cJSON_AddNumberToObject(metrics, "duration_ms", (double)artifact->metrics->duration_ms);
        cJSON_AddNumberToObject(metrics, "proof_steps", artifact->metrics->proof_steps);
        cJSON_AddNumberToObject(metrics, "complexity", artifact->metrics->complexity);
        cJSON_AddNumberToObject(metrics, "reuse_ratio", artifact->metrics->reuse_ratio);
        cJSON_AddNumberToObject(metrics, "error_count", artifact->metrics->error_count);
        cJSON_AddNumberToObject(metrics, "warning_count", artifact->metrics->warning_count);
        if (artifact->metrics->additional) {
            cJSON_AddItemToObject(metrics, "additional", cJSON_Duplicate(artifact->metrics->additional, 1));
        }
        cJSON_AddItemToObject(json, "metrics", metrics);
    }

    if (artifact->ir_hash && artifact->ir_hash[0] != '\0') {
        cJSON_AddStringToObject(json, "ir_hash", artifact->ir_hash);
    }

    return json;
}

Artifact* artifact_from_json(const cJSON* json) {
    if (!json) return NULL;

    Artifact* artifact = artifact_new();
    if (!artifact) return NULL;

    cJSON* item;

    item = cJSON_GetObjectItem(json, "id");
    if (item && cJSON_IsString(item)) artifact->id = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "spec_name");
    if (item && cJSON_IsString(item)) artifact->spec_name = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "candidate_name");
    if (item && cJSON_IsString(item)) artifact->candidate_name = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "proof_name");
    if (item && cJSON_IsString(item)) artifact->proof_name = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "success");
    if (item && cJSON_IsBool(item)) artifact->success = cJSON_IsTrue(item);

    item = cJSON_GetObjectItem(json, "timestamp");
    if (item && cJSON_IsString(item)) artifact->timestamp = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "duration");
    if (item && cJSON_IsNumber(item)) artifact->duration = (int64_t)item->valuedouble;

    item = cJSON_GetObjectItem(json, "error_message");
    if (item && cJSON_IsString(item)) artifact->error_message = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "ir_hash");
    if (item && cJSON_IsString(item)) artifact->ir_hash = str_dup_store(item->valuestring);

    item = cJSON_GetObjectItem(json, "metrics");
    if (item && cJSON_IsObject(item)) {
        artifact->metrics = metric_data_new();
        if (artifact->metrics) {
            cJSON* m;
            m = cJSON_GetObjectItem(item, "duration_ms");
            if (m && cJSON_IsNumber(m)) artifact->metrics->duration_ms = (int64_t)m->valuedouble;
            m = cJSON_GetObjectItem(item, "proof_steps");
            if (m && cJSON_IsNumber(m)) artifact->metrics->proof_steps = (int)m->valuedouble;
            m = cJSON_GetObjectItem(item, "complexity");
            if (m && cJSON_IsNumber(m)) artifact->metrics->complexity = (int)m->valuedouble;
            m = cJSON_GetObjectItem(item, "reuse_ratio");
            if (m && cJSON_IsNumber(m)) artifact->metrics->reuse_ratio = m->valuedouble;
            m = cJSON_GetObjectItem(item, "error_count");
            if (m && cJSON_IsNumber(m)) artifact->metrics->error_count = (int)m->valuedouble;
            m = cJSON_GetObjectItem(item, "warning_count");
            if (m && cJSON_IsNumber(m)) artifact->metrics->warning_count = (int)m->valuedouble;
            m = cJSON_GetObjectItem(item, "additional");
            if (m && cJSON_IsObject(m)) artifact->metrics->additional = cJSON_Duplicate(m, 1);
        }
    }

    return artifact;
}

void metric_point_free(MetricPoint* point) {
    if (!point) return;
    free(point->timestamp);
    free(point);
}

Store* store_new(const char* dir) {
    if (!dir) return NULL;

    /* Create directory if needed */
#ifdef _WIN32
    mkdir(dir);
#else
    mkdir(dir, 0755);
#endif

    Store* store = (Store*)malloc(sizeof(Store));
    if (!store) return NULL;

    store->dir = str_dup_store(dir);
    if (!store->dir) {
        free(store);
        return NULL;
    }

    return store;
}

void store_free(Store* store) {
    if (!store) return;
    free(store->dir);
    free(store);
}

char* store_save(Store* store, Artifact* artifact) {
    if (!store || !artifact) return NULL;

    /* Generate content-based ID */
    char content[1024];
    snprintf(content, sizeof(content), "%s:%s:%s:%s:%s",
             artifact->spec_name ? artifact->spec_name : "",
             artifact->candidate_name ? artifact->candidate_name : "",
             artifact->proof_name ? artifact->proof_name : "",
             artifact->timestamp ? artifact->timestamp : "",
             artifact->error_message ? artifact->error_message : "");

    char* id = sha256_first_8_bytes((uint8_t*)content, strlen(content));
    if (!id) return NULL;

    artifact->id = str_dup_store(id);

    /* Serialize to JSON */
    cJSON* json = artifact_to_json(artifact);
    if (!json) {
        free(id);
        return NULL;
    }

    char* json_str = cJSON_Print(json);
    cJSON_Delete(json);

    if (!json_str) {
        free(id);
        return NULL;
    }

    /* Build file path */
    char path[512];
    char tmp_path[520];
    snprintf(path, sizeof(path), "%s/%s.json", store->dir, id);
    snprintf(tmp_path, sizeof(tmp_path), "%s.tmp", path);

    /* Write atomically */
    FILE* f = fopen(tmp_path, "w");
    if (!f) {
        free(json_str);
        free(id);
        return NULL;
    }

    fputs(json_str, f);
    fclose(f);
    free(json_str);

    if (rename(tmp_path, path) != 0) {
        remove(tmp_path);
        free(id);
        return NULL;
    }

    return id;
}

Artifact* store_load(const Store* store, const char* id) {
    if (!store || !id) return NULL;

    char path[512];
    snprintf(path, sizeof(path), "%s/%s.json", store->dir, id);

    FILE* f = fopen(path, "r");
    if (!f) return NULL;

    fseek(f, 0, SEEK_END);
    long size = ftell(f);
    fseek(f, 0, SEEK_SET);

    char* data = (char*)malloc(size + 1);
    if (!data) {
        fclose(f);
        return NULL;
    }

    fread(data, 1, size, f);
    data[size] = '\0';
    fclose(f);

    cJSON* json = cJSON_Parse(data);
    free(data);

    if (!json) return NULL;

    Artifact* artifact = artifact_from_json(json);
    cJSON_Delete(json);

    return artifact;
}

char** store_list(const Store* store, int* out_count) {
    if (out_count) *out_count = 0;
    if (!store) return NULL;

    DIR* dir = opendir(store->dir);
    if (!dir) return NULL;

    /* Count JSON files */
    int count = 0;
    struct dirent* entry;
    while ((entry = readdir(dir)) != NULL) {
        size_t len = strlen(entry->d_name);
        if (len > 5 && strcmp(entry->d_name + len - 5, ".json") == 0) {
            count++;
        }
    }

    if (count == 0) {
        closedir(dir);
        return NULL;
    }

    char** ids = (char**)malloc(count * sizeof(char*));
    if (!ids) {
        closedir(dir);
        return NULL;
    }

    /* Collect IDs */
    rewinddir(dir);
    int i = 0;
    while ((entry = readdir(dir)) != NULL && i < count) {
        size_t len = strlen(entry->d_name);
        if (len > 5 && strcmp(entry->d_name + len - 5, ".json") == 0) {
            ids[i] = (char*)malloc(len - 4); /* Remove .json */
            if (ids[i]) {
                memcpy(ids[i], entry->d_name, len - 5);
                ids[i][len - 5] = '\0';
                i++;
            }
        }
    }

    closedir(dir);

    if (out_count) *out_count = i;
    return ids;
}

void store_list_free(char** ids, int count) {
    if (!ids) return;
    for (int i = 0; i < count; i++) {
        free(ids[i]);
    }
    free(ids);
}

Artifact** store_find_by_spec(const Store* store, const char* spec_name, int* out_count) {
    if (out_count) *out_count = 0;
    if (!store || !spec_name) return NULL;

    int id_count;
    char** ids = store_list(store, &id_count);
    if (!ids) return NULL;

    /* First pass: count matches */
    int match_count = 0;
    for (int i = 0; i < id_count; i++) {
        Artifact* a = store_load(store, ids[i]);
        if (a && a->spec_name && strcmp(a->spec_name, spec_name) == 0) {
            match_count++;
        }
        artifact_free(a);
    }

    if (match_count == 0) {
        store_list_free(ids, id_count);
        return NULL;
    }

    Artifact** artifacts = (Artifact**)malloc(match_count * sizeof(Artifact*));
    if (!artifacts) {
        store_list_free(ids, id_count);
        return NULL;
    }

    /* Second pass: collect matches */
    int j = 0;
    for (int i = 0; i < id_count && j < match_count; i++) {
        Artifact* a = store_load(store, ids[i]);
        if (a && a->spec_name && strcmp(a->spec_name, spec_name) == 0) {
            artifacts[j++] = a;
        } else {
            artifact_free(a);
        }
    }

    store_list_free(ids, id_count);

    if (out_count) *out_count = j;
    return artifacts;
}

void store_artifacts_free(Artifact** artifacts, int count) {
    if (!artifacts) return;
    for (int i = 0; i < count; i++) {
        artifact_free(artifacts[i]);
    }
    free(artifacts);
}

int store_delete(Store* store, const char* id) {
    if (!store || !id) return -1;

    char path[512];
    snprintf(path, sizeof(path), "%s/%s.json", store->dir, id);

    return remove(path);
}

Artifact** store_find_by_ir_hash(const Store* store, const char* ir_hash, int* out_count) {
    if (out_count) *out_count = 0;
    if (!store || !ir_hash) return NULL;

    int id_count;
    char** ids = store_list(store, &id_count);
    if (!ids) return NULL;

    /* Count and collect in one pass */
    Artifact** temp = (Artifact**)malloc(id_count * sizeof(Artifact*));
    if (!temp) {
        store_list_free(ids, id_count);
        return NULL;
    }

    int match_count = 0;
    for (int i = 0; i < id_count; i++) {
        Artifact* a = store_load(store, ids[i]);
        if (a && a->ir_hash && strcmp(a->ir_hash, ir_hash) == 0) {
            temp[match_count++] = a;
        } else {
            artifact_free(a);
        }
    }

    store_list_free(ids, id_count);

    if (match_count == 0) {
        free(temp);
        return NULL;
    }

    /* Shrink to fit */
    Artifact** artifacts = (Artifact**)realloc(temp, match_count * sizeof(Artifact*));
    if (!artifacts) artifacts = temp;

    if (out_count) *out_count = match_count;
    return artifacts;
}

Artifact* store_get_latest_successful(const Store* store, const char* spec_name) {
    int count;
    Artifact** artifacts = store_find_by_spec(store, spec_name, &count);
    if (!artifacts) return NULL;

    Artifact* latest = NULL;
    for (int i = 0; i < count; i++) {
        if (artifacts[i]->success) {
            if (!latest || (artifacts[i]->timestamp && latest->timestamp &&
                           strcmp(artifacts[i]->timestamp, latest->timestamp) > 0)) {
                if (latest) artifact_free(latest);
                latest = artifacts[i];
                artifacts[i] = NULL;
            }
        }
    }

    /* Free remaining */
    for (int i = 0; i < count; i++) {
        artifact_free(artifacts[i]);
    }
    free(artifacts);

    return latest;
}

static bool is_lower_better(const char* metric_name) {
    return strcmp(metric_name, "duration_ms") == 0 ||
           strcmp(metric_name, "proof_steps") == 0 ||
           strcmp(metric_name, "complexity") == 0 ||
           strcmp(metric_name, "error_count") == 0;
}

static double get_metric_value(const Artifact* a, const char* metric_name) {
    if (!a || !a->metrics) return 0.0;

    if (strcmp(metric_name, "duration_ms") == 0) return (double)a->metrics->duration_ms;
    if (strcmp(metric_name, "proof_steps") == 0) return (double)a->metrics->proof_steps;
    if (strcmp(metric_name, "complexity") == 0) return (double)a->metrics->complexity;
    if (strcmp(metric_name, "reuse_ratio") == 0) return a->metrics->reuse_ratio;
    if (strcmp(metric_name, "error_count") == 0) return (double)a->metrics->error_count;

    if (a->metrics->additional) {
        cJSON* item = cJSON_GetObjectItem(a->metrics->additional, metric_name);
        if (item && cJSON_IsNumber(item)) return item->valuedouble;
    }

    return 0.0;
}

Artifact* store_get_best_by_metric(const Store* store, const char* spec_name, const char* metric_name) {
    int count;
    Artifact** artifacts = store_find_by_spec(store, spec_name, &count);
    if (!artifacts) return NULL;

    bool lower = is_lower_better(metric_name);
    Artifact* best = NULL;
    double best_val = 0.0;

    for (int i = 0; i < count; i++) {
        if (!artifacts[i]->metrics) continue;

        double val = get_metric_value(artifacts[i], metric_name);

        if (!best || (lower && val < best_val) || (!lower && val > best_val)) {
            if (best) artifact_free(best);
            best = artifacts[i];
            best_val = val;
            artifacts[i] = NULL;
        }
    }

    /* Free remaining */
    for (int i = 0; i < count; i++) {
        artifact_free(artifacts[i]);
    }
    free(artifacts);

    return best;
}

MetricPoint** store_get_metric_history(const Store* store, const char* spec_name, const char* metric_name, int* out_count) {
    if (out_count) *out_count = 0;

    int count;
    Artifact** artifacts = store_find_by_spec(store, spec_name, &count);
    if (!artifacts) return NULL;

    MetricPoint** points = (MetricPoint**)malloc(count * sizeof(MetricPoint*));
    if (!points) {
        store_artifacts_free(artifacts, count);
        return NULL;
    }

    int point_count = 0;
    for (int i = 0; i < count; i++) {
        if (artifacts[i]->metrics) {
            MetricPoint* point = (MetricPoint*)malloc(sizeof(MetricPoint));
            if (point) {
                point->timestamp = str_dup_store(artifacts[i]->timestamp);
                point->value = get_metric_value(artifacts[i], metric_name);
                point->success = artifacts[i]->success;
                points[point_count++] = point;
            }
        }
    }

    store_artifacts_free(artifacts, count);

    if (point_count == 0) {
        free(points);
        return NULL;
    }

    if (out_count) *out_count = point_count;
    return points;
}

void store_metric_points_free(MetricPoint** points, int count) {
    if (!points) return;
    for (int i = 0; i < count; i++) {
        metric_point_free(points[i]);
    }
    free(points);
}
