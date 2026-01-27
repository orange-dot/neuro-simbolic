/**
 * Audit trail and compliance tracking module implementation.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <time.h>
#include "../include/audit.h"

/* Platform-independent SHA256 implementation (simple) */
#include <stdint.h>

/* SHA256 constants */
static const uint32_t K[64] = {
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

#define ROTR(x, n) (((x) >> (n)) | ((x) << (32 - (n))))
#define CH(x, y, z) (((x) & (y)) ^ (~(x) & (z)))
#define MAJ(x, y, z) (((x) & (y)) ^ ((x) & (z)) ^ ((y) & (z)))
#define EP0(x) (ROTR(x, 2) ^ ROTR(x, 13) ^ ROTR(x, 22))
#define EP1(x) (ROTR(x, 6) ^ ROTR(x, 11) ^ ROTR(x, 25))
#define SIG0(x) (ROTR(x, 7) ^ ROTR(x, 18) ^ ((x) >> 3))
#define SIG1(x) (ROTR(x, 17) ^ ROTR(x, 19) ^ ((x) >> 10))

static void sha256_transform(uint32_t state[8], const uint8_t data[64]) {
    uint32_t a, b, c, d, e, f, g, h, t1, t2, m[64];
    int i;

    for (i = 0; i < 16; i++) {
        m[i] = ((uint32_t)data[i * 4] << 24) |
               ((uint32_t)data[i * 4 + 1] << 16) |
               ((uint32_t)data[i * 4 + 2] << 8) |
               ((uint32_t)data[i * 4 + 3]);
    }
    for (; i < 64; i++) {
        m[i] = SIG1(m[i - 2]) + m[i - 7] + SIG0(m[i - 15]) + m[i - 16];
    }

    a = state[0]; b = state[1]; c = state[2]; d = state[3];
    e = state[4]; f = state[5]; g = state[6]; h = state[7];

    for (i = 0; i < 64; i++) {
        t1 = h + EP1(e) + CH(e, f, g) + K[i] + m[i];
        t2 = EP0(a) + MAJ(a, b, c);
        h = g; g = f; f = e; e = d + t1;
        d = c; c = b; b = a; a = t1 + t2;
    }

    state[0] += a; state[1] += b; state[2] += c; state[3] += d;
    state[4] += e; state[5] += f; state[6] += g; state[7] += h;
}

static char* sha256_hex(const uint8_t* data, size_t len) {
    uint32_t state[8] = {
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
        0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19
    };

    uint8_t block[64];
    size_t i, remaining = len;
    const uint8_t* ptr = data;

    /* Process full blocks */
    while (remaining >= 64) {
        sha256_transform(state, ptr);
        ptr += 64;
        remaining -= 64;
    }

    /* Pad final block */
    memset(block, 0, 64);
    memcpy(block, ptr, remaining);
    block[remaining] = 0x80;

    if (remaining >= 56) {
        sha256_transform(state, block);
        memset(block, 0, 64);
    }

    /* Append length in bits */
    uint64_t bits = len * 8;
    for (i = 0; i < 8; i++) {
        block[63 - i] = (uint8_t)(bits >> (i * 8));
    }
    sha256_transform(state, block);

    /* Convert to hex */
    char* hex = (char*)malloc(65);
    if (!hex) return NULL;

    for (i = 0; i < 8; i++) {
        sprintf(hex + i * 8, "%08x", state[i]);
    }
    hex[64] = '\0';

    return hex;
}

/* Entry type string conversions */
static const char* entry_type_strings[] = {
    "validation",
    "candidate",
    "proof_accept",
    "proof_reject",
    "config_change",
    "rewrite",
    "repair",
    "system_start",
    "system_stop"
};

const char* entry_type_to_string(EntryType type) {
    if (type >= 0 && type <= ENTRY_TYPE_SYSTEM_STOP) {
        return entry_type_strings[type];
    }
    return "unknown";
}

EntryType entry_type_from_string(const char* str) {
    if (!str) return ENTRY_TYPE_VALIDATION;
    for (int i = 0; i <= ENTRY_TYPE_SYSTEM_STOP; i++) {
        if (strcmp(str, entry_type_strings[i]) == 0) {
            return (EntryType)i;
        }
    }
    return ENTRY_TYPE_VALIDATION;
}

/* Helper to duplicate string */
static char* str_dup(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) {
        memcpy(dup, s, len + 1);
    }
    return dup;
}

/* Generate unique ID */
static char* generate_id(void) {
    char* id = (char*)malloc(32);
    if (!id) return NULL;
    time_t now = time(NULL);
    sprintf(id, "%ld.%d", (long)now, rand() % 1000000);
    return id;
}

/* Get current timestamp */
static char* get_timestamp(void) {
    char* ts = (char*)malloc(32);
    if (!ts) return NULL;
    time_t now = time(NULL);
    sprintf(ts, "%ldZ", (long)now);
    return ts;
}

AuditEntry* audit_entry_new(void) {
    AuditEntry* entry = (AuditEntry*)calloc(1, sizeof(AuditEntry));
    return entry;
}

void audit_entry_free(AuditEntry* entry) {
    if (!entry) return;
    free(entry->id);
    free(entry->timestamp);
    free(entry->actor);
    free(entry->action);
    free(entry->subject);
    if (entry->details) cJSON_Delete(entry->details);
    free(entry->previous_hash);
    free(entry->hash);
    free(entry->signature);
    free(entry);
}

char* audit_entry_compute_hash(const AuditEntry* entry) {
    if (!entry) return NULL;

    /* Build JSON for hashing */
    cJSON* obj = cJSON_CreateObject();
    if (!obj) return NULL;

    cJSON_AddStringToObject(obj, "id", entry->id ? entry->id : "");
    cJSON_AddStringToObject(obj, "type", entry_type_to_string(entry->entry_type));
    cJSON_AddStringToObject(obj, "timestamp", entry->timestamp ? entry->timestamp : "");
    cJSON_AddStringToObject(obj, "actor", entry->actor ? entry->actor : "");
    cJSON_AddStringToObject(obj, "action", entry->action ? entry->action : "");
    cJSON_AddStringToObject(obj, "subject", entry->subject ? entry->subject : "");

    if (entry->details) {
        cJSON_AddItemToObject(obj, "details", cJSON_Duplicate(entry->details, 1));
    } else {
        cJSON_AddObjectToObject(obj, "details");
    }

    cJSON_AddStringToObject(obj, "previous_hash", entry->previous_hash ? entry->previous_hash : "");

    char* json_str = cJSON_PrintUnformatted(obj);
    cJSON_Delete(obj);

    if (!json_str) return NULL;

    char* hash = sha256_hex((uint8_t*)json_str, strlen(json_str));
    free(json_str);

    return hash;
}

AuditTrail* audit_trail_new(const char* actor) {
    AuditTrail* trail = (AuditTrail*)calloc(1, sizeof(AuditTrail));
    if (!trail) return NULL;

    trail->capacity = 16;
    trail->entries = (AuditEntry**)calloc(trail->capacity, sizeof(AuditEntry*));
    if (!trail->entries) {
        free(trail);
        return NULL;
    }

    trail->actor = str_dup(actor ? actor : "system");
    trail->last_hash = str_dup("");
    trail->num_entries = 0;

    return trail;
}

void audit_trail_free(AuditTrail* trail) {
    if (!trail) return;

    for (int i = 0; i < trail->num_entries; i++) {
        audit_entry_free(trail->entries[i]);
    }
    free(trail->entries);
    free(trail->last_hash);
    free(trail->actor);
    free(trail);
}

static bool ensure_capacity(AuditTrail* trail) {
    if (trail->num_entries < trail->capacity) {
        return true;
    }

    int new_capacity = trail->capacity * 2;
    AuditEntry** new_entries = (AuditEntry**)realloc(
        trail->entries,
        new_capacity * sizeof(AuditEntry*)
    );
    if (!new_entries) return false;

    trail->entries = new_entries;
    trail->capacity = new_capacity;
    return true;
}

const AuditEntry* audit_trail_record(
    AuditTrail* trail,
    EntryType entry_type,
    const char* action,
    const char* subject,
    const cJSON* details
) {
    if (!trail) return NULL;
    if (!ensure_capacity(trail)) return NULL;

    AuditEntry* entry = audit_entry_new();
    if (!entry) return NULL;

    entry->id = generate_id();
    entry->entry_type = entry_type;
    entry->timestamp = get_timestamp();
    entry->actor = str_dup(trail->actor);
    entry->action = str_dup(action ? action : "");
    entry->subject = str_dup(subject ? subject : "");
    entry->details = details ? cJSON_Duplicate(details, 1) : NULL;
    entry->previous_hash = str_dup(trail->last_hash ? trail->last_hash : "");
    entry->signature = NULL;

    /* Compute hash */
    entry->hash = audit_entry_compute_hash(entry);

    /* Update trail */
    free(trail->last_hash);
    trail->last_hash = str_dup(entry->hash);
    trail->entries[trail->num_entries++] = entry;

    return entry;
}

const AuditEntry* audit_trail_record_validation(
    AuditTrail* trail,
    const char* spec_name,
    const char* candidate_name,
    bool success,
    int64_t duration_ms
) {
    cJSON* details = cJSON_CreateObject();
    if (!details) return NULL;

    cJSON_AddStringToObject(details, "spec_name", spec_name ? spec_name : "");
    cJSON_AddStringToObject(details, "candidate_name", candidate_name ? candidate_name : "");
    cJSON_AddBoolToObject(details, "success", success);
    cJSON_AddNumberToObject(details, "duration_ms", (double)duration_ms);

    const char* action = success ? "validation_succeeded" : "validation_failed";

    char subject[256];
    snprintf(subject, sizeof(subject), "%s/%s",
             spec_name ? spec_name : "",
             candidate_name ? candidate_name : "");

    const AuditEntry* entry = audit_trail_record(trail, ENTRY_TYPE_VALIDATION, action, subject, details);
    cJSON_Delete(details);

    return entry;
}

const AuditEntry* audit_trail_record_proof_decision(
    AuditTrail* trail,
    bool accept,
    const char* reason
) {
    cJSON* details = cJSON_CreateObject();
    if (!details) return NULL;

    cJSON_AddStringToObject(details, "reason", reason ? reason : "");

    EntryType type = accept ? ENTRY_TYPE_PROOF_ACCEPT : ENTRY_TYPE_PROOF_REJECT;
    const char* action = accept ? "proof_accepted" : "proof_rejected";

    const AuditEntry* entry = audit_trail_record(trail, type, action, "", details);
    cJSON_Delete(details);

    return entry;
}

const AuditEntry* audit_trail_record_rewrite(
    AuditTrail* trail,
    const char* rule_name,
    const char* original,
    const char* rewritten
) {
    cJSON* details = cJSON_CreateObject();
    if (!details) return NULL;

    cJSON_AddStringToObject(details, "rule", rule_name ? rule_name : "");
    cJSON_AddStringToObject(details, "original", original ? original : "");
    cJSON_AddStringToObject(details, "rewritten", rewritten ? rewritten : "");

    char action[256];
    snprintf(action, sizeof(action), "applied_rule_%s", rule_name ? rule_name : "");

    const AuditEntry* entry = audit_trail_record(trail, ENTRY_TYPE_REWRITE, action, rule_name, details);
    cJSON_Delete(details);

    return entry;
}

const AuditEntry* audit_trail_record_system_start(AuditTrail* trail) {
    cJSON* details = cJSON_CreateObject();
    if (!details) return NULL;

    cJSON_AddStringToObject(details, "version", "1.0.0");

    const AuditEntry* entry = audit_trail_record(trail, ENTRY_TYPE_SYSTEM_START, "system_started", "system", details);
    cJSON_Delete(details);

    return entry;
}

const AuditEntry* audit_trail_record_system_stop(AuditTrail* trail) {
    return audit_trail_record(trail, ENTRY_TYPE_SYSTEM_STOP, "system_stopped", "system", NULL);
}

const AuditEntry* const* audit_trail_get_entries(const AuditTrail* trail, int* out_count) {
    if (!trail) {
        if (out_count) *out_count = 0;
        return NULL;
    }
    if (out_count) *out_count = trail->num_entries;
    return (const AuditEntry* const*)trail->entries;
}

const AuditEntry** audit_trail_get_entries_by_type(
    const AuditTrail* trail,
    EntryType entry_type,
    int* out_count
) {
    if (!trail || trail->num_entries == 0) {
        if (out_count) *out_count = 0;
        return NULL;
    }

    /* Count matching entries */
    int count = 0;
    for (int i = 0; i < trail->num_entries; i++) {
        if (trail->entries[i]->entry_type == entry_type) {
            count++;
        }
    }

    if (count == 0) {
        if (out_count) *out_count = 0;
        return NULL;
    }

    /* Allocate result array */
    const AuditEntry** result = (const AuditEntry**)malloc(count * sizeof(AuditEntry*));
    if (!result) {
        if (out_count) *out_count = 0;
        return NULL;
    }

    /* Fill result */
    int idx = 0;
    for (int i = 0; i < trail->num_entries; i++) {
        if (trail->entries[i]->entry_type == entry_type) {
            result[idx++] = trail->entries[i];
        }
    }

    if (out_count) *out_count = count;
    return result;
}

bool audit_trail_verify(
    const AuditTrail* trail,
    char*** out_errors,
    int* out_error_count
) {
    if (out_errors) *out_errors = NULL;
    if (out_error_count) *out_error_count = 0;

    if (!trail) return true;

    char** errors = NULL;
    int error_count = 0;
    int error_capacity = 0;

    char* previous_hash = str_dup("");

    for (int i = 0; i < trail->num_entries; i++) {
        AuditEntry* entry = trail->entries[i];

        /* Check chain linkage */
        if (strcmp(entry->previous_hash ? entry->previous_hash : "", previous_hash ? previous_hash : "") != 0) {
            /* Add error */
            if (error_count >= error_capacity) {
                error_capacity = error_capacity ? error_capacity * 2 : 4;
                errors = (char**)realloc(errors, error_capacity * sizeof(char*));
            }
            char msg[256];
            snprintf(msg, sizeof(msg), "entry %d: chain broken", i);
            errors[error_count++] = str_dup(msg);
        }

        /* Verify hash */
        char* expected_hash = audit_entry_compute_hash(entry);
        if (expected_hash && entry->hash && strcmp(entry->hash, expected_hash) != 0) {
            if (error_count >= error_capacity) {
                error_capacity = error_capacity ? error_capacity * 2 : 4;
                errors = (char**)realloc(errors, error_capacity * sizeof(char*));
            }
            char msg[256];
            snprintf(msg, sizeof(msg), "entry %d: hash mismatch", i);
            errors[error_count++] = str_dup(msg);
        }
        free(expected_hash);

        free(previous_hash);
        previous_hash = str_dup(entry->hash);
    }

    free(previous_hash);

    if (out_errors) *out_errors = errors;
    if (out_error_count) *out_error_count = error_count;

    return error_count == 0;
}

AuditSummary* audit_trail_summarize(const AuditTrail* trail) {
    AuditSummary* summary = (AuditSummary*)calloc(1, sizeof(AuditSummary));
    if (!summary) return NULL;

    summary->total_entries = trail ? trail->num_entries : 0;
    summary->by_type = cJSON_CreateObject();

    if (trail) {
        int type_counts[9] = {0};
        int validation_total = 0;
        int validation_succeeded = 0;

        for (int i = 0; i < trail->num_entries; i++) {
            AuditEntry* entry = trail->entries[i];
            if (entry->entry_type >= 0 && entry->entry_type <= ENTRY_TYPE_SYSTEM_STOP) {
                type_counts[entry->entry_type]++;
            }

            if (entry->entry_type == ENTRY_TYPE_VALIDATION) {
                validation_total++;
                if (entry->details) {
                    cJSON* success = cJSON_GetObjectItem(entry->details, "success");
                    if (success && cJSON_IsTrue(success)) {
                        validation_succeeded++;
                    }
                }
            }
        }

        /* Build by_type JSON */
        for (int i = 0; i <= ENTRY_TYPE_SYSTEM_STOP; i++) {
            if (type_counts[i] > 0) {
                cJSON_AddNumberToObject(summary->by_type, entry_type_strings[i], type_counts[i]);
            }
        }

        summary->validation_stats.total = validation_total;
        summary->validation_stats.succeeded = validation_succeeded;
        summary->validation_stats.failed = validation_total - validation_succeeded;
        summary->validation_stats.success_rate = validation_total > 0
            ? (double)validation_succeeded / validation_total
            : 0.0;

        /* Verify integrity */
        summary->integrity_valid = audit_trail_verify(trail, NULL, NULL);
    }

    return summary;
}

void audit_summary_free(AuditSummary* summary) {
    if (!summary) return;
    if (summary->by_type) cJSON_Delete(summary->by_type);
    free(summary);
}

char* hash_pair(const char* left, const char* right) {
    size_t left_len = left ? strlen(left) : 0;
    size_t right_len = right ? strlen(right) : 0;
    size_t total_len = left_len + right_len;

    char* combined = (char*)malloc(total_len + 1);
    if (!combined) return NULL;

    if (left) memcpy(combined, left, left_len);
    if (right) memcpy(combined + left_len, right, right_len);
    combined[total_len] = '\0';

    char* hash = sha256_hex((uint8_t*)combined, total_len);
    free(combined);

    return hash;
}
