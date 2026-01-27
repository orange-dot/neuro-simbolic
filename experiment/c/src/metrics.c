/**
 * Metrics module implementation.
 */

#include "metrics.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <math.h>
#include <float.h>

/* Default number of weights */
#define NUM_DEFAULT_WEIGHTS 6

/* Internal helper to duplicate a string */
static char* str_dup(const char* s) {
    if (s == NULL) return NULL;
    size_t len = strlen(s) + 1;
    char* copy = malloc(len);
    if (copy) memcpy(copy, s, len);
    return copy;
}

MetricReport* metric_report_new(void) {
    MetricReport* report = calloc(1, sizeof(MetricReport));
    if (!report) return NULL;

    report->proof_success = false;
    report->duration_ms = 0;
    report->proof_steps = -1;
    report->complexity = 0;
    report->reuse_ratio = 0.0;
    report->error_count = 0;
    report->warning_count = 0;
    report->ir_hash = NULL;
    report->additional_metrics = NULL;

    return report;
}

void metric_report_free(MetricReport* report) {
    if (!report) return;
    free(report->ir_hash);
    if (report->additional_metrics) {
        cJSON_Delete(report->additional_metrics);
    }
    free(report);
}

cJSON* metric_report_to_json(const MetricReport* report) {
    if (!report) return NULL;

    cJSON* json = cJSON_CreateObject();
    if (!json) return NULL;

    cJSON_AddBoolToObject(json, "proof_success", report->proof_success);
    cJSON_AddNumberToObject(json, "duration_ms", (double)report->duration_ms);
    cJSON_AddNumberToObject(json, "proof_steps", report->proof_steps);
    cJSON_AddNumberToObject(json, "complexity", report->complexity);
    cJSON_AddNumberToObject(json, "reuse_ratio", report->reuse_ratio);
    cJSON_AddNumberToObject(json, "error_count", report->error_count);
    cJSON_AddNumberToObject(json, "warning_count", report->warning_count);

    if (report->ir_hash) {
        cJSON_AddStringToObject(json, "ir_hash", report->ir_hash);
    }

    if (report->additional_metrics) {
        cJSON_AddItemToObject(json, "additional_metrics",
                              cJSON_Duplicate(report->additional_metrics, 1));
    }

    return json;
}

MetricReport* metric_report_from_json(const cJSON* json) {
    if (!json || !cJSON_IsObject(json)) return NULL;

    MetricReport* report = metric_report_new();
    if (!report) return NULL;

    cJSON* item;

    item = cJSON_GetObjectItem(json, "proof_success");
    if (cJSON_IsBool(item)) report->proof_success = cJSON_IsTrue(item);

    item = cJSON_GetObjectItem(json, "duration_ms");
    if (cJSON_IsNumber(item)) report->duration_ms = (int64_t)item->valuedouble;

    item = cJSON_GetObjectItem(json, "proof_steps");
    if (cJSON_IsNumber(item)) report->proof_steps = (int)item->valuedouble;

    item = cJSON_GetObjectItem(json, "complexity");
    if (cJSON_IsNumber(item)) report->complexity = (int)item->valuedouble;

    item = cJSON_GetObjectItem(json, "reuse_ratio");
    if (cJSON_IsNumber(item)) report->reuse_ratio = item->valuedouble;

    item = cJSON_GetObjectItem(json, "error_count");
    if (cJSON_IsNumber(item)) report->error_count = (int)item->valuedouble;

    item = cJSON_GetObjectItem(json, "warning_count");
    if (cJSON_IsNumber(item)) report->warning_count = (int)item->valuedouble;

    item = cJSON_GetObjectItem(json, "ir_hash");
    if (cJSON_IsString(item)) report->ir_hash = str_dup(item->valuestring);

    item = cJSON_GetObjectItem(json, "additional_metrics");
    if (cJSON_IsObject(item)) report->additional_metrics = cJSON_Duplicate(item, 1);

    return report;
}

MetricWeight* default_weights(int* out_count) {
    MetricWeight* weights = calloc(NUM_DEFAULT_WEIGHTS, sizeof(MetricWeight));
    if (!weights) {
        *out_count = 0;
        return NULL;
    }

    weights[0] = (MetricWeight){str_dup("proof_success"), 1.0, true};
    weights[1] = (MetricWeight){str_dup("duration_ms"), 0.3, false};
    weights[2] = (MetricWeight){str_dup("proof_steps"), 0.2, false};
    weights[3] = (MetricWeight){str_dup("complexity"), 0.1, false};
    weights[4] = (MetricWeight){str_dup("reuse_ratio"), 0.2, true};
    weights[5] = (MetricWeight){str_dup("error_count"), 0.5, false};

    *out_count = NUM_DEFAULT_WEIGHTS;
    return weights;
}

void default_weights_free(MetricWeight* weights, int count) {
    if (!weights) return;
    for (int i = 0; i < count; i++) {
        free(weights[i].name);
    }
    free(weights);
}

Evaluator* evaluator_new(void) {
    Evaluator* eval = calloc(1, sizeof(Evaluator));
    if (!eval) return NULL;

    eval->weights = default_weights(&eval->num_weights);
    return eval;
}

Evaluator* evaluator_new_with_weights(const MetricWeight* weights, int num_weights) {
    Evaluator* eval = calloc(1, sizeof(Evaluator));
    if (!eval) return NULL;

    eval->weights = calloc(num_weights, sizeof(MetricWeight));
    if (!eval->weights) {
        free(eval);
        return NULL;
    }

    for (int i = 0; i < num_weights; i++) {
        eval->weights[i].name = str_dup(weights[i].name);
        eval->weights[i].weight = weights[i].weight;
        eval->weights[i].higher = weights[i].higher;
    }
    eval->num_weights = num_weights;

    return eval;
}

void evaluator_free(Evaluator* eval) {
    if (!eval) return;
    default_weights_free(eval->weights, eval->num_weights);
    free(eval);
}

/* Internal: get metric value by name */
static double get_metric_value(const MetricReport* m, const char* name) {
    if (!m || !name) return 0.0;

    if (strcmp(name, "proof_success") == 0) {
        return m->proof_success ? 1.0 : 0.0;
    }
    if (strcmp(name, "duration_ms") == 0) {
        return (double)m->duration_ms;
    }
    if (strcmp(name, "proof_steps") == 0) {
        return m->proof_steps < 0 ? DBL_MAX : (double)m->proof_steps;
    }
    if (strcmp(name, "complexity") == 0) {
        return (double)m->complexity;
    }
    if (strcmp(name, "reuse_ratio") == 0) {
        return m->reuse_ratio;
    }
    if (strcmp(name, "error_count") == 0) {
        return (double)m->error_count;
    }
    if (strcmp(name, "warning_count") == 0) {
        return (double)m->warning_count;
    }

    /* Check additional metrics */
    if (m->additional_metrics) {
        cJSON* item = cJSON_GetObjectItem(m->additional_metrics, name);
        if (cJSON_IsNumber(item)) {
            return item->valuedouble;
        }
    }

    return 0.0;
}

/* Internal: normalize metric value to [0, 1] */
static double normalize_metric(const char* name, double val) {
    if (strcmp(name, "proof_success") == 0) {
        return val;
    }
    if (strcmp(name, "duration_ms") == 0) {
        double n = 1.0 - val / 60000.0;
        return n < 0.0 ? 0.0 : n;
    }
    if (strcmp(name, "proof_steps") == 0) {
        if (val == DBL_MAX || val < 0) return 0.0;
        double n = 1.0 - val / 10000.0;
        return n < 0.0 ? 0.0 : n;
    }
    if (strcmp(name, "complexity") == 0) {
        double n = 1.0 - val / 100.0;
        return n < 0.0 ? 0.0 : n;
    }
    if (strcmp(name, "reuse_ratio") == 0) {
        return val;
    }
    if (strcmp(name, "error_count") == 0 || strcmp(name, "warning_count") == 0) {
        double n = 1.0 - val / 10.0;
        return n < 0.0 ? 0.0 : n;
    }

    /* Unknown metric: clamp to [0, 1] */
    if (val < 0.0) return 0.0;
    if (val > 1.0) return 1.0;
    return val;
}

ComparisonResult evaluator_compare(const Evaluator* eval,
                                   const MetricReport* a,
                                   const MetricReport* b) {
    if (!a && !b) return COMPARISON_EQUAL;
    if (!a) return COMPARISON_WORSE_THAN;
    if (!b) return COMPARISON_BETTER_THAN;

    int a_better = 0;
    int b_better = 0;

    for (int i = 0; i < eval->num_weights; i++) {
        const MetricWeight* w = &eval->weights[i];
        double a_val = get_metric_value(a, w->name);
        double b_val = get_metric_value(b, w->name);

        /* Normalize direction: higher is always better after this */
        if (!w->higher) {
            a_val = -a_val;
            b_val = -b_val;
        }

        if (a_val > b_val) {
            a_better++;
        } else if (b_val > a_val) {
            b_better++;
        }
    }

    if (a_better > 0 && b_better == 0) return COMPARISON_BETTER_THAN;
    if (b_better > 0 && a_better == 0) return COMPARISON_WORSE_THAN;
    if (a_better == 0 && b_better == 0) return COMPARISON_EQUAL;
    return COMPARISON_INCOMPARABLE;
}

double evaluator_weighted_score(const Evaluator* eval, const MetricReport* report) {
    if (!eval || !report) return 0.0;

    double score = 0.0;
    for (int i = 0; i < eval->num_weights; i++) {
        const MetricWeight* w = &eval->weights[i];
        double val = get_metric_value(report, w->name);
        double normalized = normalize_metric(w->name, val);
        score += w->weight * normalized;
    }

    return score;
}

cJSON* evaluator_normalized_scores(const Evaluator* eval, const MetricReport* report) {
    if (!eval || !report) return NULL;

    cJSON* scores = cJSON_CreateObject();
    if (!scores) return NULL;

    for (int i = 0; i < eval->num_weights; i++) {
        const MetricWeight* w = &eval->weights[i];
        double val = get_metric_value(report, w->name);
        double normalized = normalize_metric(w->name, val);
        cJSON_AddNumberToObject(scores, w->name, normalized);
    }

    return scores;
}

AcceptDecision* evaluator_should_accept(const Evaluator* eval,
                                        const MetricReport* new_report,
                                        const MetricReport* baseline_report) {
    AcceptDecision* decision = calloc(1, sizeof(AcceptDecision));
    if (!decision) return NULL;

    decision->normalized_scores = evaluator_normalized_scores(eval, new_report);

    /* No baseline: accept if proof succeeded */
    if (!baseline_report) {
        decision->accept = new_report->proof_success;
        decision->reason = str_dup(new_report->proof_success ?
                                   "no baseline, proof succeeded" :
                                   "no baseline, proof failed");
        decision->comparison = COMPARISON_BETTER_THAN;
        return decision;
    }

    decision->comparison = evaluator_compare(eval, new_report, baseline_report);

    switch (decision->comparison) {
        case COMPARISON_BETTER_THAN:
            decision->accept = true;
            decision->reason = str_dup("Pareto-dominates baseline");
            break;

        case COMPARISON_WORSE_THAN:
            decision->accept = false;
            decision->reason = str_dup("dominated by baseline");
            break;

        case COMPARISON_EQUAL:
            decision->accept = false;
            decision->reason = str_dup("equal to baseline, no improvement");
            break;

        case COMPARISON_INCOMPARABLE: {
            double new_score = evaluator_weighted_score(eval, new_report);
            double base_score = evaluator_weighted_score(eval, baseline_report);

            if (new_score > base_score) {
                decision->accept = true;
                char buf[256];
                snprintf(buf, sizeof(buf),
                         "Pareto-incomparable, better weighted score (%.3f > %.3f)",
                         new_score, base_score);
                decision->reason = str_dup(buf);
            } else {
                decision->accept = false;
                char buf[256];
                snprintf(buf, sizeof(buf),
                         "Pareto-incomparable, lower weighted score (%.3f <= %.3f)",
                         new_score, base_score);
                decision->reason = str_dup(buf);
            }
            break;
        }
    }

    return decision;
}

void accept_decision_free(AcceptDecision* decision) {
    if (!decision) return;
    free(decision->reason);
    if (decision->normalized_scores) {
        cJSON_Delete(decision->normalized_scores);
    }
    free(decision);
}

bool evaluator_is_pareto_optimal(const Evaluator* eval,
                                 const MetricReport* report,
                                 const MetricReport** others,
                                 int num_others) {
    for (int i = 0; i < num_others; i++) {
        if (evaluator_compare(eval, others[i], report) == COMPARISON_BETTER_THAN) {
            return false;
        }
    }
    return true;
}

const char* comparison_result_to_string(ComparisonResult result) {
    switch (result) {
        case COMPARISON_BETTER_THAN: return "better";
        case COMPARISON_WORSE_THAN: return "worse";
        case COMPARISON_INCOMPARABLE: return "incomparable";
        case COMPARISON_EQUAL: return "equal";
        default: return "unknown";
    }
}
