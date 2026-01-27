/**
 * Verification and anti-reward-hacking mechanisms.
 */

#ifndef VERIFY_H
#define VERIFY_H

#include <stdbool.h>
#include <stdint.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct ProofCertificate ProofCertificate;
typedef struct CapabilityProof CapabilityProof;
typedef struct CertificateBundle CertificateBundle;
typedef struct Violation Violation;
typedef struct AntiHackChecker AntiHackChecker;
typedef struct AntiHackInput AntiHackInput;
typedef struct AntiHackResult AntiHackResult;
typedef struct AntiHackSummary AntiHackSummary;

/** Violation type */
typedef enum {
    VIOLATION_NO_PROOF,
    VIOLATION_TRIVIAL_PROOFS,
    VIOLATION_EMPIRICAL_GAMING,
    VIOLATION_NO_NOVELTY,
    VIOLATION_SUSPICIOUS_PATTERN
} ViolationType;

/** ProofCertificate represents an unforgeable proof of verification */
struct ProofCertificate {
    char* spec_hash;
    char* candidate_hash;
    char* proof_hash;
    char* lean_version;
    int64_t timestamp;
    int64_t duration_ms;
    int proof_steps;
    int complexity;
    bool success;
    char* lean_output;
};

/** CapabilityProof demonstrates a novel capability */
struct CapabilityProof {
    char* name;
    char* description;
    ProofCertificate* certificate;
    char** parent_certificates;
    int parent_cert_count;
    double difficulty_score;
    double novelty_score;
};

/** CertificateBundle groups multiple certificates */
struct CertificateBundle {
    char* variant_id;
    int generation;
    ProofCertificate** certificates;
    int cert_count;
    CapabilityProof** capability_proofs;
    int cap_count;
    int total_specs;
    int successful_specs;
    int64_t total_duration_ms;
    int64_t timestamp;
};

/** Violation records a detected gaming attempt */
struct Violation {
    ViolationType type;
    char* variant_id;
    char* description;
    char* severity;
    int64_t timestamp;
    bool blocked;
};

/** AntiHackInput contains the data needed for checking */
struct AntiHackInput {
    int formal_success;
    double formal_success_rate;
    double empirical_score;
    int total_specs;
    double avg_proof_complexity;
    int trivial_proof_count;
    int novel_capability_count;
    double novelty_score;
    int generation;
};

/** AntiHackResult contains the outcome of checking */
struct AntiHackResult {
    bool passed;
    Violation** violations;
    int violation_count;
    bool blocked;
    char* reason;
};

/** AntiHackSummary summarizes statistics */
struct AntiHackSummary {
    int total_violations;
    int blocked_count;
    int by_no_proof;
    int by_trivial_proofs;
    int by_empirical_gaming;
    int by_no_novelty;
    int by_suspicious_pattern;
};

/** AntiHackChecker configuration and state */
struct AntiHackChecker {
    int min_proof_complexity;
    double max_empirical_formal_ratio;
    bool require_novel_capability;
    double min_novelty_score;
    double max_trivial_proof_ratio;
    Violation** violations;
    int violation_count;
    int violation_capacity;
};

/**
 * Compute SHA256 hash of data.
 * @param data Data to hash.
 * @param len Data length.
 * @return Hex string (caller must free), 64 chars.
 */
char* verify_hash_data(const unsigned char* data, size_t len);

/**
 * Create a new proof certificate.
 */
ProofCertificate* proof_certificate_new(const char* spec_json, const char* candidate_json,
                                         const char* proof_artifact);

/**
 * Free a proof certificate.
 */
void proof_certificate_free(ProofCertificate* cert);

/**
 * Verify certificate matches inputs.
 */
bool proof_certificate_verify(const ProofCertificate* cert,
                               const char* spec_json, const char* candidate_json);

/**
 * Get certificate hash.
 * @return Hex string (caller must free).
 */
char* proof_certificate_hash(const ProofCertificate* cert);

/**
 * Create a new capability proof.
 */
CapabilityProof* capability_proof_new(const char* name, const char* description,
                                       ProofCertificate* cert);

/**
 * Free a capability proof.
 */
void capability_proof_free(CapabilityProof* cp);

/**
 * Check if capability is novel.
 */
bool capability_proof_is_novel(const CapabilityProof* cp);

/**
 * Add parent certificate hash.
 */
void capability_proof_add_parent(CapabilityProof* cp, const char* cert_hash);

/**
 * Create a new certificate bundle.
 */
CertificateBundle* certificate_bundle_new(const char* variant_id, int generation);

/**
 * Free a certificate bundle.
 */
void certificate_bundle_free(CertificateBundle* bundle);

/**
 * Add certificate to bundle (takes ownership).
 */
void certificate_bundle_add_cert(CertificateBundle* bundle, ProofCertificate* cert);

/**
 * Add capability proof to bundle (takes ownership).
 */
void certificate_bundle_add_capability(CertificateBundle* bundle, CapabilityProof* cp);

/**
 * Get success rate.
 */
double certificate_bundle_success_rate(const CertificateBundle* bundle);

/**
 * Get average complexity of successful proofs.
 */
double certificate_bundle_avg_complexity(const CertificateBundle* bundle);

/**
 * Count novel capabilities.
 */
int certificate_bundle_novel_count(const CertificateBundle* bundle);

/**
 * Create a violation.
 */
Violation* violation_new(ViolationType type, const char* variant_id,
                          const char* description, const char* severity, bool blocked);

/**
 * Free a violation.
 */
void violation_free(Violation* v);

/**
 * Create a new anti-hack checker with defaults.
 */
AntiHackChecker* antihack_checker_new(void);

/**
 * Free an anti-hack checker.
 */
void antihack_checker_free(AntiHackChecker* checker);

/**
 * Check a variant against anti-hacking rules.
 * @return New result (caller must free).
 */
AntiHackResult* antihack_checker_check(AntiHackChecker* checker,
                                        const char* variant_id,
                                        const AntiHackInput* input);

/**
 * Free an anti-hack result.
 */
void antihack_result_free(AntiHackResult* result);

/**
 * Get violations by type.
 * @param out_count Output count.
 * @return Array of violation pointers (do not free individual items).
 */
Violation** antihack_checker_get_by_type(AntiHackChecker* checker,
                                          ViolationType type, int* out_count);

/**
 * Get blocked variant IDs.
 * @param out_count Output count.
 * @return Array of strings (caller must free array and strings).
 */
char** antihack_checker_get_blocked(AntiHackChecker* checker, int* out_count);

/**
 * Clear all violations.
 */
void antihack_checker_clear(AntiHackChecker* checker);

/**
 * Get summary.
 * @return New summary (caller must free).
 */
AntiHackSummary* antihack_checker_summary(const AntiHackChecker* checker);

/**
 * Free a summary.
 */
void antihack_summary_free(AntiHackSummary* summary);

/**
 * Convert violation type to string.
 */
const char* violation_type_to_string(ViolationType type);

#ifdef __cplusplus
}
#endif

#endif /* VERIFY_H */
