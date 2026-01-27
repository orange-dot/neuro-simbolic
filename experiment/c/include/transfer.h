/**
 * Proof transfer engine for adapting proofs between similar specifications.
 */

#ifndef TRANSFER_H
#define TRANSFER_H

#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct SpecDiff SpecDiff;
typedef struct FieldDiff FieldDiff;
typedef struct TransferCandidate TransferCandidate;
typedef struct TransferResult TransferResult;
typedef struct ProofTransferEngine ProofTransferEngine;

/** DiffMagnitude represents the magnitude of changes between specs */
typedef enum {
    DIFF_TRIVIAL,    /* Only constant changes */
    DIFF_MINOR,      /* Small expression changes */
    DIFF_MAJOR,      /* Significant changes */
    DIFF_STRUCTURAL  /* Complete restructure */
} DiffMagnitude;

/** FieldDiff contains detailed information about a single field change */
struct FieldDiff {
    char* field_name;
    char* old_value;
    char* new_value;
    int tokens_added;
    int tokens_removed;
    double similarity;
};

/** SpecDiff represents the differences between two specifications */
struct SpecDiff {
    bool state_changed;
    bool inv_changed;
    bool goal_changed;
    bool step_changed;
    bool metric_changed;
    char** changed_fields;
    int changed_fields_count;
    DiffMagnitude magnitude;
    FieldDiff** field_diffs;
    int field_diffs_count;
};

/** TransferCandidate represents a candidate for proof transfer */
struct TransferCandidate {
    char* proof_id;
    char* spec_id;
    double similarity;
    char* match_reason;
    char** tactics;
    int tactics_count;
    char* lean_code;
    SpecDiff* diff;
};

/** TransferResult contains the outcome of a proof transfer attempt */
struct TransferResult {
    bool success;
    char* source_proof_id;
    char* source_spec_id;
    double similarity;
    char** adapted_tactics;
    int adapted_tactics_count;
    SpecDiff* diff;
    char* transfer_approach;
    double confidence;
    char** warnings;
    int warnings_count;
    char* adapted_lean_code;
};

/** ProofTransferEngine handles proof adaptation */
struct ProofTransferEngine {
    double threshold;
    int max_candidates;
};

/**
 * Create a new FieldDiff.
 */
FieldDiff* field_diff_new(const char* field_name);

/**
 * Free a FieldDiff.
 */
void field_diff_free(FieldDiff* fd);

/**
 * Create a new SpecDiff.
 */
SpecDiff* spec_diff_new(void);

/**
 * Free a SpecDiff.
 */
void spec_diff_free(SpecDiff* diff);

/**
 * Add a changed field to SpecDiff.
 */
void spec_diff_add_changed_field(SpecDiff* diff, const char* field);

/**
 * Add a field diff to SpecDiff.
 */
void spec_diff_add_field_diff(SpecDiff* diff, FieldDiff* fd);

/**
 * Check if SpecDiff is transferable (trivial or minor magnitude).
 */
bool spec_diff_is_transferable(const SpecDiff* diff);

/**
 * Check if SpecDiff requires adaptation.
 */
bool spec_diff_requires_adaptation(const SpecDiff* diff);

/**
 * Get suggested approach for a SpecDiff.
 * @return Static string (do not free).
 */
const char* spec_diff_suggested_approach(const SpecDiff* diff);

/**
 * Compute Jaccard similarity between two JSON strings.
 */
double json_similarity(const char* a, const char* b);

/**
 * Compute the difference between two specs.
 * @param old_spec JSON object with fields: state, inv, goal, step, metric.
 * @param new_spec JSON object with same fields.
 * @return New SpecDiff (caller must free).
 */
SpecDiff* compute_spec_diff(const cJSON* old_spec, const cJSON* new_spec);

/**
 * Create a new TransferCandidate.
 */
TransferCandidate* transfer_candidate_new(const char* proof_id, const char* spec_id, double similarity);

/**
 * Free a TransferCandidate.
 */
void transfer_candidate_free(TransferCandidate* tc);

/**
 * Add a tactic to TransferCandidate.
 */
void transfer_candidate_add_tactic(TransferCandidate* tc, const char* tactic);

/**
 * Create a new TransferResult.
 */
TransferResult* transfer_result_new(void);

/**
 * Free a TransferResult.
 */
void transfer_result_free(TransferResult* tr);

/**
 * Add an adapted tactic to TransferResult.
 */
void transfer_result_add_tactic(TransferResult* tr, const char* tactic);

/**
 * Add a warning to TransferResult.
 */
void transfer_result_add_warning(TransferResult* tr, const char* warning);

/**
 * Create a new ProofTransferEngine.
 */
ProofTransferEngine* transfer_engine_new(double threshold);

/**
 * Free a ProofTransferEngine.
 */
void transfer_engine_free(ProofTransferEngine* engine);

/**
 * Adapt a proof for a target specification.
 * @param engine The transfer engine.
 * @param candidate The source candidate.
 * @param target_spec The target specification (JSON object).
 * @return New TransferResult (caller must free).
 */
TransferResult* transfer_engine_adapt(
    const ProofTransferEngine* engine,
    const TransferCandidate* candidate,
    const cJSON* target_spec
);

/**
 * Convert DiffMagnitude to string.
 */
const char* diff_magnitude_to_string(DiffMagnitude mag);

/**
 * Parse DiffMagnitude from string.
 */
DiffMagnitude diff_magnitude_from_string(const char* str);

#ifdef __cplusplus
}
#endif

#endif /* TRANSFER_H */
