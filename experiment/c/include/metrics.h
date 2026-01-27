/**
 * Metrics module for quantitative evaluation of proof improvements.
 *
 * Provides Pareto dominance comparison and weighted scoring for proof attempts.
 */

#ifndef METRICS_H
#define METRICS_H

#include <stdint.h>
#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct MetricReport MetricReport;
typedef struct MetricWeight MetricWeight;
typedef struct AcceptDecision AcceptDecision;
typedef struct Evaluator Evaluator;

/** Result of comparing two MetricReports */
typedef enum {
    COMPARISON_WORSE_THAN = -1,
    COMPARISON_INCOMPARABLE = 0,
    COMPARISON_BETTER_THAN = 1,
    COMPARISON_EQUAL = 2
} ComparisonResult;

/** MetricReport captures quantitative measurements for a proof attempt */
struct MetricReport {
    bool proof_success;
    int64_t duration_ms;
    int proof_steps;          /* -1 if not available */
    int complexity;
    double reuse_ratio;       /* 0.0 to 1.0 */
    int error_count;
    int warning_count;
    char* ir_hash;            /* may be NULL */
    cJSON* additional_metrics; /* JSON object, may be NULL */
};

/** MetricWeight defines the weight for a metric in multi-objective optimization */
struct MetricWeight {
    char* name;
    double weight;
    bool higher;              /* true if higher values are better */
};

/** AcceptDecision represents whether a candidate should be accepted */
struct AcceptDecision {
    bool accept;
    char* reason;
    ComparisonResult comparison;
    cJSON* normalized_scores; /* JSON object, may be NULL */
};

/** Evaluator compares MetricReports using Pareto dominance */
struct Evaluator {
    MetricWeight* weights;
    int num_weights;
};

/**
 * Create a new MetricReport with default values.
 * @return New MetricReport (caller must free with metric_report_free).
 */
MetricReport* metric_report_new(void);

/**
 * Free a MetricReport.
 * @param report Report to free (may be NULL).
 */
void metric_report_free(MetricReport* report);

/**
 * Convert MetricReport to JSON.
 * @param report Report to convert.
 * @return cJSON object (caller must free with cJSON_Delete), or NULL on error.
 */
cJSON* metric_report_to_json(const MetricReport* report);

/**
 * Parse MetricReport from JSON.
 * @param json JSON object to parse.
 * @return New MetricReport (caller must free), or NULL on error.
 */
MetricReport* metric_report_from_json(const cJSON* json);

/**
 * Get the default metric weights.
 * @param out_count Output parameter for number of weights.
 * @return Array of MetricWeight (caller must free with default_weights_free).
 */
MetricWeight* default_weights(int* out_count);

/**
 * Free default weights array.
 * @param weights Array to free.
 * @param count Number of weights.
 */
void default_weights_free(MetricWeight* weights, int count);

/**
 * Create a new Evaluator with default weights.
 * @return New Evaluator (caller must free with evaluator_free).
 */
Evaluator* evaluator_new(void);

/**
 * Create an Evaluator with custom weights.
 * @param weights Array of weights (copied).
 * @param num_weights Number of weights.
 * @return New Evaluator (caller must free with evaluator_free).
 */
Evaluator* evaluator_new_with_weights(const MetricWeight* weights, int num_weights);

/**
 * Free an Evaluator.
 * @param eval Evaluator to free (may be NULL).
 */
void evaluator_free(Evaluator* eval);

/**
 * Compare two MetricReports using Pareto dominance.
 * @param eval Evaluator to use.
 * @param a First report (may be NULL).
 * @param b Second report (may be NULL).
 * @return Comparison result.
 */
ComparisonResult evaluator_compare(const Evaluator* eval,
                                   const MetricReport* a,
                                   const MetricReport* b);

/**
 * Calculate weighted score for a report.
 * @param eval Evaluator to use.
 * @param report Report to score (may be NULL).
 * @return Weighted score (higher is better).
 */
double evaluator_weighted_score(const Evaluator* eval, const MetricReport* report);

/**
 * Get normalized scores for all metrics.
 * @param eval Evaluator to use.
 * @param report Report to normalize.
 * @return cJSON object with metric names as keys (caller must free), or NULL.
 */
cJSON* evaluator_normalized_scores(const Evaluator* eval, const MetricReport* report);

/**
 * Decide whether to accept a new candidate.
 * @param eval Evaluator to use.
 * @param new_report New candidate report.
 * @param baseline_report Baseline report (may be NULL).
 * @return AcceptDecision (caller must free with accept_decision_free).
 */
AcceptDecision* evaluator_should_accept(const Evaluator* eval,
                                        const MetricReport* new_report,
                                        const MetricReport* baseline_report);

/**
 * Free an AcceptDecision.
 * @param decision Decision to free (may be NULL).
 */
void accept_decision_free(AcceptDecision* decision);

/**
 * Check if a report is Pareto-optimal in a set.
 * @param eval Evaluator to use.
 * @param report Report to check.
 * @param others Array of other reports.
 * @param num_others Number of other reports.
 * @return true if Pareto-optimal.
 */
bool evaluator_is_pareto_optimal(const Evaluator* eval,
                                 const MetricReport* report,
                                 const MetricReport** others,
                                 int num_others);

/**
 * Get string representation of ComparisonResult.
 * @param result Comparison result.
 * @return Static string (do not free).
 */
const char* comparison_result_to_string(ComparisonResult result);

#ifdef __cplusplus
}
#endif

#endif /* METRICS_H */
