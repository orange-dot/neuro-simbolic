/**
 * CEGIS (Counterexample-Guided Inductive Synthesis) and repair engine.
 */

#ifndef SYNTHESIS_H
#define SYNTHESIS_H

#include <stdbool.h>
#include <stdint.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct RepairAction RepairAction;
typedef struct RepairEngine RepairEngine;
typedef struct RepairSummary RepairSummary;
typedef struct Diagnostic Diagnostic;
typedef struct CEGISConfig CEGISConfig;
typedef struct CEGISResult CEGISResult;

/** Repair category classifies repair actions */
typedef enum {
    REPAIR_OPERATOR_REPLACE,
    REPAIR_GUARD_ADD,
    REPAIR_TERM_REPLACE,
    REPAIR_STRUCTURAL_CHANGE,
    REPAIR_BOUND_ADJUST
} RepairCategory;

/** Diagnostic category from verification */
typedef enum {
    DIAG_TACTIC_FAILED,
    DIAG_GOAL_NOT_PROVED,
    DIAG_TYPE_MISMATCH,
    DIAG_UNKNOWN_IDENTIFIER,
    DIAG_OTHER
} DiagnosticCategory;

/** Diagnostic from verification */
struct Diagnostic {
    DiagnosticCategory category;
    char* message;
    int line;
    int column;
};

/** RepairAction represents a single repair action */
struct RepairAction {
    char* name;
    char* description;
    double confidence;
    RepairCategory category;
};

/** RepairEngine generates repair actions */
struct RepairEngine {
    int max_repairs;
};

/** RepairSummary provides statistics */
struct RepairSummary {
    int total_attempts;
    int successful_repairs;
    int by_operator_replace;
    int by_guard_add;
    int by_term_replace;
    int by_structural_change;
    int by_bound_adjust;
    char* most_effective;
    double average_confidence;
};

/** CEGIS configuration */
struct CEGISConfig {
    int max_iterations;
    int max_candidates;
    int timeout_ms;
    bool enable_rewrite;
};

/** CEGIS result */
struct CEGISResult {
    bool success;
    cJSON* candidate;
    int iterations;
    int candidates_explored;
    RepairAction** repair_history;
    int repair_history_count;
    Diagnostic** final_diagnostics;
    int final_diagnostics_count;
    int64_t duration_ms;
};

/**
 * Create a new diagnostic.
 */
Diagnostic* diagnostic_new(DiagnosticCategory category, const char* message);

/**
 * Free a diagnostic.
 */
void diagnostic_free(Diagnostic* d);

/**
 * Create a new repair action.
 */
RepairAction* repair_action_new(const char* name, const char* description,
                                 double confidence, RepairCategory category);

/**
 * Free a repair action.
 */
void repair_action_free(RepairAction* ra);

/**
 * Create a new repair engine.
 */
RepairEngine* repair_engine_new(void);

/**
 * Free a repair engine.
 */
void repair_engine_free(RepairEngine* engine);

/**
 * Set max repairs.
 */
void repair_engine_set_max_repairs(RepairEngine* engine, int max);

/**
 * Generate repair actions for a candidate.
 * @param engine The repair engine.
 * @param candidate The candidate expression (JSON).
 * @param diagnostics Array of diagnostics.
 * @param diag_count Number of diagnostics.
 * @param out_count Output parameter for number of repairs.
 * @return Array of repair actions (caller must free each and the array).
 */
RepairAction** repair_engine_generate(
    const RepairEngine* engine,
    const cJSON* candidate,
    Diagnostic** diagnostics,
    int diag_count,
    int* out_count
);

/**
 * Create repair summary from history.
 * @param history Array of repair actions.
 * @param count Number of actions.
 * @return New summary (caller must free).
 */
RepairSummary* repair_summary_from_history(RepairAction** history, int count);

/**
 * Free a repair summary.
 */
void repair_summary_free(RepairSummary* summary);

/**
 * Get default CEGIS configuration.
 */
CEGISConfig cegis_config_default(void);

/**
 * Create a new CEGIS result (initially failed).
 */
CEGISResult* cegis_result_new(void);

/**
 * Free a CEGIS result.
 */
void cegis_result_free(CEGISResult* result);

/**
 * Add repair to CEGIS result history.
 */
void cegis_result_add_repair(CEGISResult* result, RepairAction* repair);

/**
 * Add diagnostic to CEGIS result.
 */
void cegis_result_add_diagnostic(CEGISResult* result, Diagnostic* diag);

/**
 * Convert repair category to string.
 */
const char* repair_category_to_string(RepairCategory cat);

/**
 * Convert diagnostic category to string.
 */
const char* diagnostic_category_to_string(DiagnosticCategory cat);

#ifdef __cplusplus
}
#endif

#endif /* SYNTHESIS_H */
