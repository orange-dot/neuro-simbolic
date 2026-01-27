/**
 * Proof transfer engine for adapting proofs between similar specifications.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <ctype.h>
#include "../include/transfer.h"

/* Helper to duplicate string */
static char* str_dup_tr(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) memcpy(dup, s, len + 1);
    return dup;
}

/* Tokenize a string for similarity calculation */
static char** tokenize(const char* s, int* count) {
    *count = 0;
    if (!s || !*s) return NULL;

    /* Count potential tokens */
    int capacity = 64;
    char** tokens = (char**)malloc(capacity * sizeof(char*));
    if (!tokens) return NULL;

    char buffer[256];
    int buf_idx = 0;

    for (const char* p = s; *p; p++) {
        if (isalnum((unsigned char)*p)) {
            if (buf_idx < 255) {
                buffer[buf_idx++] = (char)tolower((unsigned char)*p);
            }
        } else {
            if (buf_idx > 0) {
                buffer[buf_idx] = '\0';
                if (*count >= capacity) {
                    capacity *= 2;
                    char** new_tokens = (char**)realloc(tokens, capacity * sizeof(char*));
                    if (!new_tokens) {
                        for (int i = 0; i < *count; i++) free(tokens[i]);
                        free(tokens);
                        return NULL;
                    }
                    tokens = new_tokens;
                }
                tokens[*count] = str_dup_tr(buffer);
                (*count)++;
                buf_idx = 0;
            }
        }
    }

    /* Final token */
    if (buf_idx > 0) {
        buffer[buf_idx] = '\0';
        if (*count >= capacity) {
            capacity *= 2;
            char** new_tokens = (char**)realloc(tokens, capacity * sizeof(char*));
            if (!new_tokens) {
                for (int i = 0; i < *count; i++) free(tokens[i]);
                free(tokens);
                return NULL;
            }
            tokens = new_tokens;
        }
        tokens[*count] = str_dup_tr(buffer);
        (*count)++;
    }

    return tokens;
}

static void free_tokens(char** tokens, int count) {
    if (!tokens) return;
    for (int i = 0; i < count; i++) free(tokens[i]);
    free(tokens);
}

/* Simple hash for string set (linear probing) */
typedef struct {
    char** keys;
    int capacity;
    int count;
} StringSet;

static StringSet* stringset_new(int capacity) {
    StringSet* ss = (StringSet*)calloc(1, sizeof(StringSet));
    if (!ss) return NULL;
    ss->capacity = capacity > 16 ? capacity : 16;
    ss->keys = (char**)calloc(ss->capacity, sizeof(char*));
    if (!ss->keys) {
        free(ss);
        return NULL;
    }
    return ss;
}

static void stringset_free(StringSet* ss) {
    if (!ss) return;
    for (int i = 0; i < ss->capacity; i++) {
        free(ss->keys[i]);
    }
    free(ss->keys);
    free(ss);
}

static unsigned int hash_string(const char* s) {
    unsigned int h = 0;
    while (*s) {
        h = h * 31 + (unsigned char)*s++;
    }
    return h;
}

static bool stringset_add(StringSet* ss, const char* key) {
    if (!ss || !key) return false;
    if (ss->count * 2 >= ss->capacity) return false; /* Too full */

    unsigned int h = hash_string(key) % ss->capacity;
    while (ss->keys[h]) {
        if (strcmp(ss->keys[h], key) == 0) return false; /* Already exists */
        h = (h + 1) % ss->capacity;
    }
    ss->keys[h] = str_dup_tr(key);
    ss->count++;
    return true;
}

static bool stringset_contains(const StringSet* ss, const char* key) {
    if (!ss || !key) return false;
    unsigned int h = hash_string(key) % ss->capacity;
    int start = h;
    while (ss->keys[h]) {
        if (strcmp(ss->keys[h], key) == 0) return true;
        h = (h + 1) % ss->capacity;
        if (h == start) break;
    }
    return false;
}

double json_similarity(const char* a, const char* b) {
    if (!a && !b) return 1.0;
    if (!a || !b) return 0.0;
    if (strlen(a) == 0 && strlen(b) == 0) return 1.0;
    if (strlen(a) == 0 || strlen(b) == 0) return 0.0;
    if (strcmp(a, b) == 0) return 1.0;

    int count_a = 0, count_b = 0;
    char** tokens_a = tokenize(a, &count_a);
    char** tokens_b = tokenize(b, &count_b);

    if (count_a == 0 && count_b == 0) {
        free_tokens(tokens_a, count_a);
        free_tokens(tokens_b, count_b);
        return 1.0;
    }
    if (count_a == 0 || count_b == 0) {
        free_tokens(tokens_a, count_a);
        free_tokens(tokens_b, count_b);
        return 0.0;
    }

    /* Build set for A */
    StringSet* set_a = stringset_new(count_a * 3);
    for (int i = 0; i < count_a; i++) {
        stringset_add(set_a, tokens_a[i]);
    }

    /* Count intersection */
    int intersection = 0;
    StringSet* matched = stringset_new(count_b * 3);
    for (int i = 0; i < count_b; i++) {
        if (stringset_contains(set_a, tokens_b[i]) && !stringset_contains(matched, tokens_b[i])) {
            intersection++;
            stringset_add(matched, tokens_b[i]);
        }
    }

    /* Union = |A| + |B| - intersection (using unique counts) */
    StringSet* union_set = stringset_new((count_a + count_b) * 3);
    for (int i = 0; i < count_a; i++) {
        stringset_add(union_set, tokens_a[i]);
    }
    for (int i = 0; i < count_b; i++) {
        stringset_add(union_set, tokens_b[i]);
    }
    int union_count = union_set->count;

    stringset_free(set_a);
    stringset_free(matched);
    stringset_free(union_set);
    free_tokens(tokens_a, count_a);
    free_tokens(tokens_b, count_b);

    if (union_count == 0) return 0.0;
    return (double)intersection / (double)union_count;
}

FieldDiff* field_diff_new(const char* field_name) {
    FieldDiff* fd = (FieldDiff*)calloc(1, sizeof(FieldDiff));
    if (!fd) return NULL;
    fd->field_name = str_dup_tr(field_name);
    return fd;
}

void field_diff_free(FieldDiff* fd) {
    if (!fd) return;
    free(fd->field_name);
    free(fd->old_value);
    free(fd->new_value);
    free(fd);
}

SpecDiff* spec_diff_new(void) {
    SpecDiff* diff = (SpecDiff*)calloc(1, sizeof(SpecDiff));
    if (!diff) return NULL;
    diff->magnitude = DIFF_TRIVIAL;
    return diff;
}

void spec_diff_free(SpecDiff* diff) {
    if (!diff) return;
    for (int i = 0; i < diff->changed_fields_count; i++) {
        free(diff->changed_fields[i]);
    }
    free(diff->changed_fields);
    for (int i = 0; i < diff->field_diffs_count; i++) {
        field_diff_free(diff->field_diffs[i]);
    }
    free(diff->field_diffs);
    free(diff);
}

void spec_diff_add_changed_field(SpecDiff* diff, const char* field) {
    if (!diff || !field) return;
    int new_count = diff->changed_fields_count + 1;
    char** new_arr = (char**)realloc(diff->changed_fields, new_count * sizeof(char*));
    if (!new_arr) return;
    diff->changed_fields = new_arr;
    diff->changed_fields[diff->changed_fields_count] = str_dup_tr(field);
    diff->changed_fields_count = new_count;
}

void spec_diff_add_field_diff(SpecDiff* diff, FieldDiff* fd) {
    if (!diff || !fd) return;
    int new_count = diff->field_diffs_count + 1;
    FieldDiff** new_arr = (FieldDiff**)realloc(diff->field_diffs, new_count * sizeof(FieldDiff*));
    if (!new_arr) return;
    diff->field_diffs = new_arr;
    diff->field_diffs[diff->field_diffs_count] = fd;
    diff->field_diffs_count = new_count;
}

bool spec_diff_is_transferable(const SpecDiff* diff) {
    if (!diff) return false;
    return diff->magnitude == DIFF_TRIVIAL || diff->magnitude == DIFF_MINOR;
}

bool spec_diff_requires_adaptation(const SpecDiff* diff) {
    if (!diff) return false;
    return diff->magnitude != DIFF_TRIVIAL && diff->changed_fields_count > 0;
}

const char* spec_diff_suggested_approach(const SpecDiff* diff) {
    if (!diff) return "unknown";
    switch (diff->magnitude) {
        case DIFF_TRIVIAL: return "direct_transfer";
        case DIFF_MINOR: return "adapt_tactics";
        case DIFF_MAJOR: return "tactics_as_hints";
        case DIFF_STRUCTURAL: return "new_proof_required";
        default: return "unknown";
    }
}

const char* diff_magnitude_to_string(DiffMagnitude mag) {
    switch (mag) {
        case DIFF_TRIVIAL: return "trivial";
        case DIFF_MINOR: return "minor";
        case DIFF_MAJOR: return "major";
        case DIFF_STRUCTURAL: return "structural";
        default: return "unknown";
    }
}

DiffMagnitude diff_magnitude_from_string(const char* str) {
    if (!str) return DIFF_STRUCTURAL;
    if (strcmp(str, "trivial") == 0) return DIFF_TRIVIAL;
    if (strcmp(str, "minor") == 0) return DIFF_MINOR;
    if (strcmp(str, "major") == 0) return DIFF_MAJOR;
    if (strcmp(str, "structural") == 0) return DIFF_STRUCTURAL;
    return DIFF_STRUCTURAL;
}

static DiffMagnitude compute_magnitude(SpecDiff* diff) {
    if (diff->state_changed) return DIFF_STRUCTURAL;
    if (diff->changed_fields_count == 0) return DIFF_TRIVIAL;

    /* Calculate average similarity */
    double total_sim = 0.0;
    int count = 0;
    for (int i = 0; i < diff->field_diffs_count; i++) {
        total_sim += diff->field_diffs[i]->similarity;
        count++;
    }

    double avg_sim = count > 0 ? total_sim / count : 0.0;

    /* Count significant changes */
    int sig_changes = 0;
    if (diff->inv_changed) sig_changes++;
    if (diff->goal_changed) sig_changes++;
    if (diff->step_changed) sig_changes++;

    if (avg_sim >= 0.9 && sig_changes <= 1) return DIFF_TRIVIAL;
    if (avg_sim >= 0.7 && sig_changes <= 2) return DIFF_MINOR;
    if (avg_sim >= 0.4) return DIFF_MAJOR;
    return DIFF_STRUCTURAL;
}

SpecDiff* compute_spec_diff(const cJSON* old_spec, const cJSON* new_spec) {
    if (!old_spec || !new_spec) {
        SpecDiff* diff = spec_diff_new();
        if (diff) diff->magnitude = DIFF_STRUCTURAL;
        return diff;
    }

    SpecDiff* diff = spec_diff_new();
    if (!diff) return NULL;

    /* Compare state */
    cJSON* old_state = cJSON_GetObjectItem(old_spec, "state");
    cJSON* new_state = cJSON_GetObjectItem(new_spec, "state");
    const char* old_state_str = old_state && cJSON_IsString(old_state) ? old_state->valuestring : "";
    const char* new_state_str = new_state && cJSON_IsString(new_state) ? new_state->valuestring : "";
    if (strcmp(old_state_str, new_state_str) != 0) {
        diff->state_changed = true;
        spec_diff_add_changed_field(diff, "state");
        FieldDiff* fd = field_diff_new("state");
        if (fd) {
            fd->similarity = json_similarity(old_state_str, new_state_str);
            spec_diff_add_field_diff(diff, fd);
        }
    }

    /* Compare inv */
    cJSON* old_inv = cJSON_GetObjectItem(old_spec, "inv");
    cJSON* new_inv = cJSON_GetObjectItem(new_spec, "inv");
    char* old_inv_str = old_inv ? cJSON_PrintUnformatted(old_inv) : NULL;
    char* new_inv_str = new_inv ? cJSON_PrintUnformatted(new_inv) : NULL;
    if ((old_inv_str || new_inv_str) &&
        (!old_inv_str || !new_inv_str || strcmp(old_inv_str, new_inv_str) != 0)) {
        diff->inv_changed = true;
        spec_diff_add_changed_field(diff, "inv");
        FieldDiff* fd = field_diff_new("inv");
        if (fd) {
            fd->old_value = old_inv_str ? str_dup_tr(old_inv_str) : NULL;
            fd->new_value = new_inv_str ? str_dup_tr(new_inv_str) : NULL;
            fd->similarity = json_similarity(old_inv_str, new_inv_str);
            spec_diff_add_field_diff(diff, fd);
        }
    }
    free(old_inv_str);
    free(new_inv_str);

    /* Compare goal */
    cJSON* old_goal = cJSON_GetObjectItem(old_spec, "goal");
    cJSON* new_goal = cJSON_GetObjectItem(new_spec, "goal");
    char* old_goal_str = old_goal ? cJSON_PrintUnformatted(old_goal) : NULL;
    char* new_goal_str = new_goal ? cJSON_PrintUnformatted(new_goal) : NULL;
    if ((old_goal_str || new_goal_str) &&
        (!old_goal_str || !new_goal_str || strcmp(old_goal_str, new_goal_str) != 0)) {
        diff->goal_changed = true;
        spec_diff_add_changed_field(diff, "goal");
        FieldDiff* fd = field_diff_new("goal");
        if (fd) {
            fd->old_value = old_goal_str ? str_dup_tr(old_goal_str) : NULL;
            fd->new_value = new_goal_str ? str_dup_tr(new_goal_str) : NULL;
            fd->similarity = json_similarity(old_goal_str, new_goal_str);
            spec_diff_add_field_diff(diff, fd);
        }
    }
    free(old_goal_str);
    free(new_goal_str);

    /* Compare step */
    cJSON* old_step = cJSON_GetObjectItem(old_spec, "step");
    cJSON* new_step = cJSON_GetObjectItem(new_spec, "step");
    char* old_step_str = old_step ? cJSON_PrintUnformatted(old_step) : NULL;
    char* new_step_str = new_step ? cJSON_PrintUnformatted(new_step) : NULL;
    if ((old_step_str || new_step_str) &&
        (!old_step_str || !new_step_str || strcmp(old_step_str, new_step_str) != 0)) {
        diff->step_changed = true;
        spec_diff_add_changed_field(diff, "step");
        FieldDiff* fd = field_diff_new("step");
        if (fd) {
            fd->old_value = old_step_str ? str_dup_tr(old_step_str) : NULL;
            fd->new_value = new_step_str ? str_dup_tr(new_step_str) : NULL;
            fd->similarity = json_similarity(old_step_str, new_step_str);
            spec_diff_add_field_diff(diff, fd);
        }
    }
    free(old_step_str);
    free(new_step_str);

    /* Compare metric */
    cJSON* old_metric = cJSON_GetObjectItem(old_spec, "metric");
    cJSON* new_metric = cJSON_GetObjectItem(new_spec, "metric");
    char* old_metric_str = old_metric ? cJSON_PrintUnformatted(old_metric) : NULL;
    char* new_metric_str = new_metric ? cJSON_PrintUnformatted(new_metric) : NULL;
    if ((old_metric_str || new_metric_str) &&
        (!old_metric_str || !new_metric_str || strcmp(old_metric_str, new_metric_str) != 0)) {
        diff->metric_changed = true;
        spec_diff_add_changed_field(diff, "metric");
        FieldDiff* fd = field_diff_new("metric");
        if (fd) {
            fd->old_value = old_metric_str ? str_dup_tr(old_metric_str) : NULL;
            fd->new_value = new_metric_str ? str_dup_tr(new_metric_str) : NULL;
            fd->similarity = json_similarity(old_metric_str, new_metric_str);
            spec_diff_add_field_diff(diff, fd);
        }
    }
    free(old_metric_str);
    free(new_metric_str);

    diff->magnitude = compute_magnitude(diff);
    return diff;
}

TransferCandidate* transfer_candidate_new(const char* proof_id, const char* spec_id, double similarity) {
    TransferCandidate* tc = (TransferCandidate*)calloc(1, sizeof(TransferCandidate));
    if (!tc) return NULL;
    tc->proof_id = str_dup_tr(proof_id);
    tc->spec_id = str_dup_tr(spec_id);
    tc->similarity = similarity;
    return tc;
}

void transfer_candidate_free(TransferCandidate* tc) {
    if (!tc) return;
    free(tc->proof_id);
    free(tc->spec_id);
    free(tc->match_reason);
    for (int i = 0; i < tc->tactics_count; i++) {
        free(tc->tactics[i]);
    }
    free(tc->tactics);
    free(tc->lean_code);
    spec_diff_free(tc->diff);
    free(tc);
}

void transfer_candidate_add_tactic(TransferCandidate* tc, const char* tactic) {
    if (!tc || !tactic) return;
    int new_count = tc->tactics_count + 1;
    char** new_arr = (char**)realloc(tc->tactics, new_count * sizeof(char*));
    if (!new_arr) return;
    tc->tactics = new_arr;
    tc->tactics[tc->tactics_count] = str_dup_tr(tactic);
    tc->tactics_count = new_count;
}

TransferResult* transfer_result_new(void) {
    return (TransferResult*)calloc(1, sizeof(TransferResult));
}

void transfer_result_free(TransferResult* tr) {
    if (!tr) return;
    free(tr->source_proof_id);
    free(tr->source_spec_id);
    for (int i = 0; i < tr->adapted_tactics_count; i++) {
        free(tr->adapted_tactics[i]);
    }
    free(tr->adapted_tactics);
    spec_diff_free(tr->diff);
    free(tr->transfer_approach);
    for (int i = 0; i < tr->warnings_count; i++) {
        free(tr->warnings[i]);
    }
    free(tr->warnings);
    free(tr->adapted_lean_code);
    free(tr);
}

void transfer_result_add_tactic(TransferResult* tr, const char* tactic) {
    if (!tr || !tactic) return;
    int new_count = tr->adapted_tactics_count + 1;
    char** new_arr = (char**)realloc(tr->adapted_tactics, new_count * sizeof(char*));
    if (!new_arr) return;
    tr->adapted_tactics = new_arr;
    tr->adapted_tactics[tr->adapted_tactics_count] = str_dup_tr(tactic);
    tr->adapted_tactics_count = new_count;
}

void transfer_result_add_warning(TransferResult* tr, const char* warning) {
    if (!tr || !warning) return;
    int new_count = tr->warnings_count + 1;
    char** new_arr = (char**)realloc(tr->warnings, new_count * sizeof(char*));
    if (!new_arr) return;
    tr->warnings = new_arr;
    tr->warnings[tr->warnings_count] = str_dup_tr(warning);
    tr->warnings_count = new_count;
}

ProofTransferEngine* transfer_engine_new(double threshold) {
    ProofTransferEngine* engine = (ProofTransferEngine*)calloc(1, sizeof(ProofTransferEngine));
    if (!engine) return NULL;
    engine->threshold = threshold > 0 ? threshold : 0.7;
    engine->max_candidates = 10;
    return engine;
}

void transfer_engine_free(ProofTransferEngine* engine) {
    free(engine);
}

TransferResult* transfer_engine_adapt(
    const ProofTransferEngine* engine,
    const TransferCandidate* candidate,
    const cJSON* target_spec
) {
    (void)target_spec; /* Used for future diff computation */
    if (!engine || !candidate) return NULL;

    TransferResult* result = transfer_result_new();
    if (!result) return NULL;

    result->source_proof_id = str_dup_tr(candidate->proof_id);
    result->source_spec_id = str_dup_tr(candidate->spec_id);
    result->similarity = candidate->similarity;

    /* Use existing diff or would need to compute (simplified - use existing) */
    SpecDiff* diff = candidate->diff;
    DiffMagnitude mag = diff ? diff->magnitude : DIFF_STRUCTURAL;

    /* Copy tactics based on magnitude */
    switch (mag) {
        case DIFF_TRIVIAL:
            result->transfer_approach = str_dup_tr("direct_transfer");
            result->confidence = 0.95;
            result->success = true;
            /* Copy tactics directly */
            for (int i = 0; i < candidate->tactics_count; i++) {
                transfer_result_add_tactic(result, candidate->tactics[i]);
            }
            break;

        case DIFF_MINOR:
            result->transfer_approach = str_dup_tr("adapt_tactics");
            result->confidence = 0.75;
            result->success = true;
            /* Copy tactics with try wrappers for safety */
            for (int i = 0; i < candidate->tactics_count; i++) {
                const char* tactic = candidate->tactics[i];
                if (strncmp(tactic, "try", 3) != 0 && strncmp(tactic, "--", 2) != 0) {
                    char buf[512];
                    snprintf(buf, sizeof(buf), "try { %s }", tactic);
                    transfer_result_add_tactic(result, buf);
                } else {
                    transfer_result_add_tactic(result, tactic);
                }
            }
            /* Add retry variants */
            transfer_result_add_tactic(result, "try { assumption }");
            transfer_result_add_tactic(result, "try { trivial }");
            break;

        case DIFF_MAJOR:
            result->transfer_approach = str_dup_tr("tactics_as_hints");
            result->confidence = 0.4;
            result->success = true;
            transfer_result_add_warning(result, "major changes detected, tactics are hints only");
            /* Copy original tactics */
            for (int i = 0; i < candidate->tactics_count; i++) {
                transfer_result_add_tactic(result, candidate->tactics[i]);
            }
            /* Add generic fallbacks */
            transfer_result_add_tactic(result, "try { simp [*] }");
            transfer_result_add_tactic(result, "try { omega }");
            transfer_result_add_tactic(result, "try { decide }");
            transfer_result_add_tactic(result, "try { ring }");
            break;

        case DIFF_STRUCTURAL:
            result->transfer_approach = str_dup_tr("new_proof_required");
            result->confidence = 0.0;
            result->success = false;
            transfer_result_add_warning(result, "structural changes require new proof");
            /* Provide original tactics as reference */
            for (int i = 0; i < candidate->tactics_count; i++) {
                transfer_result_add_tactic(result, candidate->tactics[i]);
            }
            break;
    }

    /* Adapt lean code if available */
    if (candidate->lean_code && strlen(candidate->lean_code) > 0) {
        char buf[4096];
        if (mag == DIFF_TRIVIAL) {
            snprintf(buf, sizeof(buf), "-- Adapted (trivial transfer)\n%s", candidate->lean_code);
        } else {
            snprintf(buf, sizeof(buf), "-- Adapted (%s transfer, may need adjustment)\n%s",
                diff_magnitude_to_string(mag), candidate->lean_code);
        }
        result->adapted_lean_code = str_dup_tr(buf);
    }

    return result;
}
