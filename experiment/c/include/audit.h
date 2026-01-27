/**
 * Audit trail and compliance tracking module.
 *
 * Provides cryptographically-chained audit entries for tracking all system operations.
 */

#ifndef AUDIT_H
#define AUDIT_H

#include <stdint.h>
#include <stdbool.h>
#include <time.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct AuditEntry AuditEntry;
typedef struct AuditTrail AuditTrail;
typedef struct AuditSummary AuditSummary;
typedef struct ValidationStats ValidationStats;

/** Entry types for audit entries */
typedef enum {
    ENTRY_TYPE_VALIDATION = 0,
    ENTRY_TYPE_CANDIDATE = 1,
    ENTRY_TYPE_PROOF_ACCEPT = 2,
    ENTRY_TYPE_PROOF_REJECT = 3,
    ENTRY_TYPE_CONFIG_CHANGE = 4,
    ENTRY_TYPE_REWRITE = 5,
    ENTRY_TYPE_REPAIR = 6,
    ENTRY_TYPE_SYSTEM_START = 7,
    ENTRY_TYPE_SYSTEM_STOP = 8
} EntryType;

/** A single audit trail entry */
struct AuditEntry {
    char* id;
    EntryType entry_type;
    char* timestamp;
    char* actor;
    char* action;
    char* subject;
    cJSON* details;           /* JSON object, may be NULL */
    char* previous_hash;
    char* hash;
    char* signature;          /* May be NULL */
};

/** Audit trail manager */
struct AuditTrail {
    AuditEntry** entries;
    int num_entries;
    int capacity;
    char* last_hash;
    char* actor;
};

/** Validation statistics */
struct ValidationStats {
    int total;
    int succeeded;
    int failed;
    double success_rate;
};

/** Summary of the audit trail */
struct AuditSummary {
    int total_entries;
    cJSON* by_type;           /* JSON object with counts per type */
    ValidationStats validation_stats;
    bool integrity_valid;
};

/**
 * Get string representation of entry type.
 * @param type Entry type.
 * @return Static string (do not free).
 */
const char* entry_type_to_string(EntryType type);

/**
 * Parse entry type from string.
 * @param str String to parse.
 * @return Entry type, or ENTRY_TYPE_VALIDATION on unknown.
 */
EntryType entry_type_from_string(const char* str);

/**
 * Create a new audit entry.
 * @return New entry (caller must free with audit_entry_free).
 */
AuditEntry* audit_entry_new(void);

/**
 * Free an audit entry.
 * @param entry Entry to free (may be NULL).
 */
void audit_entry_free(AuditEntry* entry);

/**
 * Compute the hash of an entry.
 * @param entry Entry to hash.
 * @return SHA256 hex string (caller must free), or NULL on error.
 */
char* audit_entry_compute_hash(const AuditEntry* entry);

/**
 * Create a new audit trail.
 * @param actor Actor name for this trail.
 * @return New trail (caller must free with audit_trail_free).
 */
AuditTrail* audit_trail_new(const char* actor);

/**
 * Free an audit trail.
 * @param trail Trail to free (may be NULL).
 */
void audit_trail_free(AuditTrail* trail);

/**
 * Record a new entry.
 * @param trail Trail to record to.
 * @param entry_type Type of entry.
 * @param action Action description.
 * @param subject Subject of the action.
 * @param details Additional details (may be NULL, will be copied).
 * @return Pointer to the recorded entry (owned by trail), or NULL on error.
 */
const AuditEntry* audit_trail_record(
    AuditTrail* trail,
    EntryType entry_type,
    const char* action,
    const char* subject,
    const cJSON* details
);

/**
 * Record a validation attempt.
 * @param trail Trail to record to.
 * @param spec_name Name of the spec.
 * @param candidate_name Name of the candidate.
 * @param success Whether validation succeeded.
 * @param duration_ms Duration in milliseconds.
 * @return Pointer to the recorded entry, or NULL on error.
 */
const AuditEntry* audit_trail_record_validation(
    AuditTrail* trail,
    const char* spec_name,
    const char* candidate_name,
    bool success,
    int64_t duration_ms
);

/**
 * Record a proof decision.
 * @param trail Trail to record to.
 * @param accept Whether proof was accepted.
 * @param reason Reason for decision.
 * @return Pointer to the recorded entry, or NULL on error.
 */
const AuditEntry* audit_trail_record_proof_decision(
    AuditTrail* trail,
    bool accept,
    const char* reason
);

/**
 * Record a rewrite operation.
 * @param trail Trail to record to.
 * @param rule_name Name of the rewrite rule.
 * @param original Original expression.
 * @param rewritten Rewritten expression.
 * @return Pointer to the recorded entry, or NULL on error.
 */
const AuditEntry* audit_trail_record_rewrite(
    AuditTrail* trail,
    const char* rule_name,
    const char* original,
    const char* rewritten
);

/**
 * Record system start.
 * @param trail Trail to record to.
 * @return Pointer to the recorded entry, or NULL on error.
 */
const AuditEntry* audit_trail_record_system_start(AuditTrail* trail);

/**
 * Record system stop.
 * @param trail Trail to record to.
 * @return Pointer to the recorded entry, or NULL on error.
 */
const AuditEntry* audit_trail_record_system_stop(AuditTrail* trail);

/**
 * Get all entries.
 * @param trail Trail to get entries from.
 * @param out_count Output parameter for number of entries.
 * @return Array of entry pointers (owned by trail), or NULL if empty.
 */
const AuditEntry* const* audit_trail_get_entries(const AuditTrail* trail, int* out_count);

/**
 * Get entries by type.
 * @param trail Trail to search.
 * @param entry_type Type to filter by.
 * @param out_count Output parameter for number of entries.
 * @return Array of entry pointers (caller must free array, not entries), or NULL.
 */
const AuditEntry** audit_trail_get_entries_by_type(
    const AuditTrail* trail,
    EntryType entry_type,
    int* out_count
);

/**
 * Verify the integrity of the audit trail.
 * @param trail Trail to verify.
 * @param out_errors Output array of error strings (caller must free array and strings).
 * @param out_error_count Output parameter for number of errors.
 * @return true if valid, false if integrity errors found.
 */
bool audit_trail_verify(
    const AuditTrail* trail,
    char*** out_errors,
    int* out_error_count
);

/**
 * Get summary statistics.
 * @param trail Trail to summarize.
 * @return Summary (caller must free with audit_summary_free).
 */
AuditSummary* audit_trail_summarize(const AuditTrail* trail);

/**
 * Free an audit summary.
 * @param summary Summary to free (may be NULL).
 */
void audit_summary_free(AuditSummary* summary);

/**
 * Compute SHA256 hash of two strings concatenated.
 * @param left Left string.
 * @param right Right string.
 * @return SHA256 hex string (caller must free), or NULL on error.
 */
char* hash_pair(const char* left, const char* right);

#ifdef __cplusplus
}
#endif

#endif /* AUDIT_H */
