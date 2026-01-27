/**
 * CEGIS (Counterexample-Guided Inductive Synthesis) and repair engine.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include "../include/synthesis.h"

/* Helper to duplicate string */
static char* str_dup_syn(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) memcpy(dup, s, len + 1);
    return dup;
}

const char* repair_category_to_string(RepairCategory cat) {
    switch (cat) {
        case REPAIR_OPERATOR_REPLACE: return "operator_replace";
        case REPAIR_GUARD_ADD: return "guard_add";
        case REPAIR_TERM_REPLACE: return "term_replace";
        case REPAIR_STRUCTURAL_CHANGE: return "structural_change";
        case REPAIR_BOUND_ADJUST: return "bound_adjust";
        default: return "unknown";
    }
}

const char* diagnostic_category_to_string(DiagnosticCategory cat) {
    switch (cat) {
        case DIAG_TACTIC_FAILED: return "tactic_failed";
        case DIAG_GOAL_NOT_PROVED: return "goal_not_proved";
        case DIAG_TYPE_MISMATCH: return "type_mismatch";
        case DIAG_UNKNOWN_IDENTIFIER: return "unknown_identifier";
        case DIAG_OTHER: return "other";
        default: return "unknown";
    }
}

Diagnostic* diagnostic_new(DiagnosticCategory category, const char* message) {
    Diagnostic* d = (Diagnostic*)calloc(1, sizeof(Diagnostic));
    if (!d) return NULL;
    d->category = category;
    d->message = str_dup_syn(message);
    return d;
}

void diagnostic_free(Diagnostic* d) {
    if (!d) return;
    free(d->message);
    free(d);
}

RepairAction* repair_action_new(const char* name, const char* description,
                                 double confidence, RepairCategory category) {
    RepairAction* ra = (RepairAction*)calloc(1, sizeof(RepairAction));
    if (!ra) return NULL;
    ra->name = str_dup_syn(name);
    ra->description = str_dup_syn(description);
    ra->confidence = confidence;
    ra->category = category;
    return ra;
}

void repair_action_free(RepairAction* ra) {
    if (!ra) return;
    free(ra->name);
    free(ra->description);
    free(ra);
}

RepairEngine* repair_engine_new(void) {
    RepairEngine* engine = (RepairEngine*)calloc(1, sizeof(RepairEngine));
    if (!engine) return NULL;
    engine->max_repairs = 10;
    return engine;
}

void repair_engine_free(RepairEngine* engine) {
    free(engine);
}

void repair_engine_set_max_repairs(RepairEngine* engine, int max) {
    if (engine && max > 0) {
        engine->max_repairs = max;
    }
}

/* Check if any diagnostic matches categories */
static bool has_diagnostic_category(Diagnostic** diagnostics, int count,
                                    DiagnosticCategory cat1, DiagnosticCategory cat2) {
    for (int i = 0; i < count; i++) {
        if (diagnostics[i] && (diagnostics[i]->category == cat1 || diagnostics[i]->category == cat2)) {
            return true;
        }
    }
    return false;
}

/* Check if message contains substring (case insensitive) */
static bool message_contains(Diagnostic** diagnostics, int count, const char* substr) {
    for (int i = 0; i < count; i++) {
        if (diagnostics[i] && diagnostics[i]->message) {
            /* Simple case-insensitive search */
            const char* msg = diagnostics[i]->message;
            size_t msg_len = strlen(msg);
            size_t sub_len = strlen(substr);
            for (size_t j = 0; j + sub_len <= msg_len; j++) {
                bool match = true;
                for (size_t k = 0; k < sub_len && match; k++) {
                    char c1 = msg[j + k];
                    char c2 = substr[k];
                    if (c1 >= 'A' && c1 <= 'Z') c1 += 32;
                    if (c2 >= 'A' && c2 <= 'Z') c2 += 32;
                    if (c1 != c2) match = false;
                }
                if (match) return true;
            }
        }
    }
    return false;
}

/* Sort repairs by confidence (bubble sort for simplicity) */
static void sort_repairs(RepairAction** repairs, int count) {
    for (int i = 0; i < count - 1; i++) {
        for (int j = 0; j < count - i - 1; j++) {
            if (repairs[j]->confidence < repairs[j + 1]->confidence) {
                RepairAction* tmp = repairs[j];
                repairs[j] = repairs[j + 1];
                repairs[j + 1] = tmp;
            }
        }
    }
}

RepairAction** repair_engine_generate(
    const RepairEngine* engine,
    const cJSON* candidate,
    Diagnostic** diagnostics,
    int diag_count,
    int* out_count
) {
    if (out_count) *out_count = 0;
    if (!engine) return NULL;

    int capacity = 32;
    RepairAction** repairs = (RepairAction**)malloc(capacity * sizeof(RepairAction*));
    if (!repairs) return NULL;
    int count = 0;

    char* candidate_str = candidate ? cJSON_PrintUnformatted(candidate) : NULL;

    /* Strategy 1: Operator replace (applicable on tactic/goal failures) */
    if (has_diagnostic_category(diagnostics, diag_count, DIAG_TACTIC_FAILED, DIAG_GOAL_NOT_PROVED)) {
        struct { const char* from; const char* to; double conf; } replacements[] = {
            {"\"add\"", "\"sub\"", 0.3},
            {"\"sub\"", "\"add\"", 0.3},
            {"\"mul\"", "\"div\"", 0.2},
            {"\"div\"", "\"mul\"", 0.2},
            {"\"le\"", "\"lt\"", 0.4},
            {"\"lt\"", "\"le\"", 0.4},
            {"\"ge\"", "\"gt\"", 0.4},
            {"\"gt\"", "\"ge\"", 0.4},
            {"\"pred\"", "\"succ\"", 0.3},
            {"\"succ\"", "\"pred\"", 0.3},
        };

        for (size_t i = 0; i < sizeof(replacements) / sizeof(replacements[0]); i++) {
            if (candidate_str && strstr(candidate_str, replacements[i].from)) {
                char name[64], desc[128];
                snprintf(name, sizeof(name), "replace_%s_with_%s",
                         replacements[i].from + 1, replacements[i].to + 1);
                /* Remove quotes from name */
                char* q = name;
                while (*q) { if (*q == '"') *q = '_'; q++; }
                snprintf(desc, sizeof(desc), "Replace %s operator with %s",
                         replacements[i].from, replacements[i].to);

                if (count < capacity) {
                    repairs[count++] = repair_action_new(name, desc,
                                                          replacements[i].conf,
                                                          REPAIR_OPERATOR_REPLACE);
                }
            }
        }
    }

    /* Strategy 2: Guard add (applicable on goal not proved) */
    if (has_diagnostic_category(diagnostics, diag_count, DIAG_GOAL_NOT_PROVED, DIAG_GOAL_NOT_PROVED)) {
        struct { const char* desc; double conf; } guards[] = {
            {"s > 0", 0.4},
            {"s <= 0 (goal check)", 0.3},
            {"s != 0", 0.35},
        };

        for (size_t i = 0; i < sizeof(guards) / sizeof(guards[0]); i++) {
            char name[64], description[128];
            snprintf(name, sizeof(name), "add_guard_%s", guards[i].desc);
            snprintf(description, sizeof(description), "Add guard condition: %s", guards[i].desc);

            if (count < capacity) {
                repairs[count++] = repair_action_new(name, description,
                                                      guards[i].conf, REPAIR_GUARD_ADD);
            }
        }
    }

    /* Strategy 3: Term modify (always applicable) */
    {
        if (count < capacity) {
            repairs[count++] = repair_action_new("wrap_pred",
                                                  "Wrap expression in pred",
                                                  0.25, REPAIR_TERM_REPLACE);
        }
        if (count < capacity) {
            repairs[count++] = repair_action_new("wrap_succ",
                                                  "Wrap expression in succ",
                                                  0.25, REPAIR_TERM_REPLACE);
        }
    }

    /* Strategy 4: Bound adjust (on bound/less/greater messages) */
    if (message_contains(diagnostics, diag_count, "bound") ||
        message_contains(diagnostics, diag_count, "less") ||
        message_contains(diagnostics, diag_count, "greater")) {

        struct { const char* from; const char* to; double conf; } adjustments[] = {
            {"{\"nat\":0}", "{\"nat\":1}", 0.3},
            {"{\"nat\":1}", "{\"nat\":0}", 0.3},
            {"{\"nat\":1}", "{\"nat\":2}", 0.2},
        };

        for (size_t i = 0; i < sizeof(adjustments) / sizeof(adjustments[0]); i++) {
            if (candidate_str && strstr(candidate_str, adjustments[i].from)) {
                char name[64], desc[128];
                snprintf(name, sizeof(name), "adjust_%zu_to_%zu", i, i);
                snprintf(desc, sizeof(desc), "Adjust constant %s to %s",
                         adjustments[i].from, adjustments[i].to);

                if (count < capacity) {
                    repairs[count++] = repair_action_new(name, desc,
                                                          adjustments[i].conf,
                                                          REPAIR_BOUND_ADJUST);
                }
            }
        }
    }

    free(candidate_str);

    /* Sort by confidence */
    sort_repairs(repairs, count);

    /* Limit to max repairs */
    if (count > engine->max_repairs) {
        for (int i = engine->max_repairs; i < count; i++) {
            repair_action_free(repairs[i]);
        }
        count = engine->max_repairs;
    }

    if (out_count) *out_count = count;
    return repairs;
}

RepairSummary* repair_summary_from_history(RepairAction** history, int count) {
    RepairSummary* summary = (RepairSummary*)calloc(1, sizeof(RepairSummary));
    if (!summary) return NULL;

    summary->total_attempts = count;

    if (count == 0) {
        return summary;
    }

    double total_conf = 0.0;
    int max_cat_count = 0;
    const char* max_cat_name = NULL;

    for (int i = 0; i < count; i++) {
        if (!history[i]) continue;

        total_conf += history[i]->confidence;

        switch (history[i]->category) {
            case REPAIR_OPERATOR_REPLACE:
                summary->by_operator_replace++;
                if (summary->by_operator_replace > max_cat_count) {
                    max_cat_count = summary->by_operator_replace;
                    max_cat_name = "operator_replace";
                }
                break;
            case REPAIR_GUARD_ADD:
                summary->by_guard_add++;
                if (summary->by_guard_add > max_cat_count) {
                    max_cat_count = summary->by_guard_add;
                    max_cat_name = "guard_add";
                }
                break;
            case REPAIR_TERM_REPLACE:
                summary->by_term_replace++;
                if (summary->by_term_replace > max_cat_count) {
                    max_cat_count = summary->by_term_replace;
                    max_cat_name = "term_replace";
                }
                break;
            case REPAIR_STRUCTURAL_CHANGE:
                summary->by_structural_change++;
                if (summary->by_structural_change > max_cat_count) {
                    max_cat_count = summary->by_structural_change;
                    max_cat_name = "structural_change";
                }
                break;
            case REPAIR_BOUND_ADJUST:
                summary->by_bound_adjust++;
                if (summary->by_bound_adjust > max_cat_count) {
                    max_cat_count = summary->by_bound_adjust;
                    max_cat_name = "bound_adjust";
                }
                break;
        }
    }

    summary->average_confidence = total_conf / count;
    summary->most_effective = max_cat_name ? str_dup_syn(max_cat_name) : NULL;

    return summary;
}

void repair_summary_free(RepairSummary* summary) {
    if (!summary) return;
    free(summary->most_effective);
    free(summary);
}

CEGISConfig cegis_config_default(void) {
    CEGISConfig config;
    config.max_iterations = 10;
    config.max_candidates = 20;
    config.timeout_ms = 300000; /* 5 minutes */
    config.enable_rewrite = true;
    return config;
}

CEGISResult* cegis_result_new(void) {
    return (CEGISResult*)calloc(1, sizeof(CEGISResult));
}

void cegis_result_free(CEGISResult* result) {
    if (!result) return;

    if (result->candidate) cJSON_Delete(result->candidate);

    for (int i = 0; i < result->repair_history_count; i++) {
        repair_action_free(result->repair_history[i]);
    }
    free(result->repair_history);

    for (int i = 0; i < result->final_diagnostics_count; i++) {
        diagnostic_free(result->final_diagnostics[i]);
    }
    free(result->final_diagnostics);

    free(result);
}

void cegis_result_add_repair(CEGISResult* result, RepairAction* repair) {
    if (!result || !repair) return;

    int new_count = result->repair_history_count + 1;
    RepairAction** new_arr = (RepairAction**)realloc(
        result->repair_history, new_count * sizeof(RepairAction*));
    if (!new_arr) return;

    result->repair_history = new_arr;
    result->repair_history[result->repair_history_count] = repair;
    result->repair_history_count = new_count;
}

void cegis_result_add_diagnostic(CEGISResult* result, Diagnostic* diag) {
    if (!result || !diag) return;

    int new_count = result->final_diagnostics_count + 1;
    Diagnostic** new_arr = (Diagnostic**)realloc(
        result->final_diagnostics, new_count * sizeof(Diagnostic*));
    if (!new_arr) return;

    result->final_diagnostics = new_arr;
    result->final_diagnostics[result->final_diagnostics_count] = diag;
    result->final_diagnostics_count = new_count;
}
