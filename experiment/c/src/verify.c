/**
 * Verification and anti-reward-hacking mechanisms.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <time.h>
#include "../include/verify.h"

/* Embedded SHA256 implementation */
static const uint32_t k256[64] = {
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

#define ROTR32(x, n) (((x) >> (n)) | ((x) << (32 - (n))))
#define CH(x, y, z) (((x) & (y)) ^ (~(x) & (z)))
#define MAJ(x, y, z) (((x) & (y)) ^ ((x) & (z)) ^ ((y) & (z)))
#define EP0(x) (ROTR32(x, 2) ^ ROTR32(x, 13) ^ ROTR32(x, 22))
#define EP1(x) (ROTR32(x, 6) ^ ROTR32(x, 11) ^ ROTR32(x, 25))
#define SIG0(x) (ROTR32(x, 7) ^ ROTR32(x, 18) ^ ((x) >> 3))
#define SIG1(x) (ROTR32(x, 17) ^ ROTR32(x, 19) ^ ((x) >> 10))

static void sha256_transform(uint32_t state[8], const unsigned char data[64]) {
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
        t1 = h + EP1(e) + CH(e, f, g) + k256[i] + m[i];
        t2 = EP0(a) + MAJ(a, b, c);
        h = g; g = f; f = e; e = d + t1;
        d = c; c = b; b = a; a = t1 + t2;
    }

    state[0] += a; state[1] += b; state[2] += c; state[3] += d;
    state[4] += e; state[5] += f; state[6] += g; state[7] += h;
}

static void sha256(const unsigned char* data, size_t len, unsigned char hash[32]) {
    uint32_t state[8] = {
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
        0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19
    };
    unsigned char block[64];
    size_t i, blocks;
    uint64_t bits = len * 8;

    blocks = len / 64;
    for (i = 0; i < blocks; i++) {
        sha256_transform(state, data + i * 64);
    }

    size_t rem = len % 64;
    memset(block, 0, 64);
    if (rem) memcpy(block, data + blocks * 64, rem);
    block[rem] = 0x80;

    if (rem >= 56) {
        sha256_transform(state, block);
        memset(block, 0, 64);
    }

    for (i = 0; i < 8; i++) {
        block[63 - i] = (unsigned char)(bits >> (i * 8));
    }
    sha256_transform(state, block);

    for (i = 0; i < 8; i++) {
        hash[i * 4] = (unsigned char)(state[i] >> 24);
        hash[i * 4 + 1] = (unsigned char)(state[i] >> 16);
        hash[i * 4 + 2] = (unsigned char)(state[i] >> 8);
        hash[i * 4 + 3] = (unsigned char)(state[i]);
    }
}

/* Helper to duplicate string */
static char* str_dup_ver(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) memcpy(dup, s, len + 1);
    return dup;
}

char* verify_hash_data(const unsigned char* data, size_t len) {
    unsigned char hash[32];
    sha256(data, len, hash);

    char* hex = (char*)malloc(65);
    if (!hex) return NULL;

    for (int i = 0; i < 32; i++) {
        sprintf(hex + i * 2, "%02x", hash[i]);
    }
    hex[64] = '\0';
    return hex;
}

ProofCertificate* proof_certificate_new(const char* spec_json, const char* candidate_json,
                                         const char* proof_artifact) {
    ProofCertificate* cert = (ProofCertificate*)calloc(1, sizeof(ProofCertificate));
    if (!cert) return NULL;

    if (spec_json) {
        cert->spec_hash = verify_hash_data((const unsigned char*)spec_json, strlen(spec_json));
    }
    if (candidate_json) {
        cert->candidate_hash = verify_hash_data((const unsigned char*)candidate_json, strlen(candidate_json));
    }
    if (proof_artifact) {
        cert->proof_hash = verify_hash_data((const unsigned char*)proof_artifact, strlen(proof_artifact));
    }

    cert->timestamp = (int64_t)time(NULL);
    return cert;
}

void proof_certificate_free(ProofCertificate* cert) {
    if (!cert) return;
    free(cert->spec_hash);
    free(cert->candidate_hash);
    free(cert->proof_hash);
    free(cert->lean_version);
    free(cert->lean_output);
    free(cert);
}

bool proof_certificate_verify(const ProofCertificate* cert,
                               const char* spec_json, const char* candidate_json) {
    if (!cert || !spec_json || !candidate_json) return false;

    char* spec_hash = verify_hash_data((const unsigned char*)spec_json, strlen(spec_json));
    char* cand_hash = verify_hash_data((const unsigned char*)candidate_json, strlen(candidate_json));

    bool result = spec_hash && cand_hash &&
                  cert->spec_hash && cert->candidate_hash &&
                  strcmp(spec_hash, cert->spec_hash) == 0 &&
                  strcmp(cand_hash, cert->candidate_hash) == 0;

    free(spec_hash);
    free(cand_hash);
    return result;
}

char* proof_certificate_hash(const ProofCertificate* cert) {
    if (!cert) return NULL;

    /* Serialize to JSON-like string for hashing */
    char buf[2048];
    snprintf(buf, sizeof(buf),
             "{\"spec\":\"%s\",\"cand\":\"%s\",\"proof\":\"%s\",\"ts\":%lld,\"ok\":%d}",
             cert->spec_hash ? cert->spec_hash : "",
             cert->candidate_hash ? cert->candidate_hash : "",
             cert->proof_hash ? cert->proof_hash : "",
             (long long)cert->timestamp,
             cert->success ? 1 : 0);

    return verify_hash_data((const unsigned char*)buf, strlen(buf));
}

CapabilityProof* capability_proof_new(const char* name, const char* description,
                                       ProofCertificate* cert) {
    CapabilityProof* cp = (CapabilityProof*)calloc(1, sizeof(CapabilityProof));
    if (!cp) return NULL;

    cp->name = str_dup_ver(name);
    cp->description = str_dup_ver(description);
    cp->certificate = cert;
    return cp;
}

void capability_proof_free(CapabilityProof* cp) {
    if (!cp) return;
    free(cp->name);
    free(cp->description);
    proof_certificate_free(cp->certificate);
    for (int i = 0; i < cp->parent_cert_count; i++) {
        free(cp->parent_certificates[i]);
    }
    free(cp->parent_certificates);
    free(cp);
}

bool capability_proof_is_novel(const CapabilityProof* cp) {
    if (!cp || !cp->certificate) return false;

    char* cert_hash = proof_certificate_hash(cp->certificate);
    if (!cert_hash) return false;

    bool is_novel = true;
    for (int i = 0; i < cp->parent_cert_count; i++) {
        if (cp->parent_certificates[i] && strcmp(cp->parent_certificates[i], cert_hash) == 0) {
            is_novel = false;
            break;
        }
    }

    free(cert_hash);
    return is_novel;
}

void capability_proof_add_parent(CapabilityProof* cp, const char* cert_hash) {
    if (!cp || !cert_hash) return;

    int new_count = cp->parent_cert_count + 1;
    char** new_arr = (char**)realloc(cp->parent_certificates, new_count * sizeof(char*));
    if (!new_arr) return;

    cp->parent_certificates = new_arr;
    cp->parent_certificates[cp->parent_cert_count] = str_dup_ver(cert_hash);
    cp->parent_cert_count = new_count;
}

CertificateBundle* certificate_bundle_new(const char* variant_id, int generation) {
    CertificateBundle* bundle = (CertificateBundle*)calloc(1, sizeof(CertificateBundle));
    if (!bundle) return NULL;

    bundle->variant_id = str_dup_ver(variant_id);
    bundle->generation = generation;
    bundle->timestamp = (int64_t)time(NULL);
    return bundle;
}

void certificate_bundle_free(CertificateBundle* bundle) {
    if (!bundle) return;
    free(bundle->variant_id);
    for (int i = 0; i < bundle->cert_count; i++) {
        proof_certificate_free(bundle->certificates[i]);
    }
    free(bundle->certificates);
    for (int i = 0; i < bundle->cap_count; i++) {
        capability_proof_free(bundle->capability_proofs[i]);
    }
    free(bundle->capability_proofs);
    free(bundle);
}

void certificate_bundle_add_cert(CertificateBundle* bundle, ProofCertificate* cert) {
    if (!bundle || !cert) return;

    int new_count = bundle->cert_count + 1;
    ProofCertificate** new_arr = (ProofCertificate**)realloc(
        bundle->certificates, new_count * sizeof(ProofCertificate*));
    if (!new_arr) return;

    bundle->certificates = new_arr;
    bundle->certificates[bundle->cert_count] = cert;
    bundle->cert_count = new_count;

    bundle->total_specs++;
    if (cert->success) {
        bundle->successful_specs++;
    }
    bundle->total_duration_ms += cert->duration_ms;
}

void certificate_bundle_add_capability(CertificateBundle* bundle, CapabilityProof* cp) {
    if (!bundle || !cp) return;

    int new_count = bundle->cap_count + 1;
    CapabilityProof** new_arr = (CapabilityProof**)realloc(
        bundle->capability_proofs, new_count * sizeof(CapabilityProof*));
    if (!new_arr) return;

    bundle->capability_proofs = new_arr;
    bundle->capability_proofs[bundle->cap_count] = cp;
    bundle->cap_count = new_count;
}

double certificate_bundle_success_rate(const CertificateBundle* bundle) {
    if (!bundle || bundle->total_specs == 0) return 0.0;
    return (double)bundle->successful_specs / (double)bundle->total_specs;
}

double certificate_bundle_avg_complexity(const CertificateBundle* bundle) {
    if (!bundle) return 0.0;

    int count = 0;
    int total = 0;
    for (int i = 0; i < bundle->cert_count; i++) {
        if (bundle->certificates[i] && bundle->certificates[i]->success) {
            total += bundle->certificates[i]->complexity;
            count++;
        }
    }

    return count > 0 ? (double)total / count : 0.0;
}

int certificate_bundle_novel_count(const CertificateBundle* bundle) {
    if (!bundle) return 0;

    int count = 0;
    for (int i = 0; i < bundle->cap_count; i++) {
        if (capability_proof_is_novel(bundle->capability_proofs[i])) {
            count++;
        }
    }
    return count;
}

Violation* violation_new(ViolationType type, const char* variant_id,
                          const char* description, const char* severity, bool blocked) {
    Violation* v = (Violation*)calloc(1, sizeof(Violation));
    if (!v) return NULL;

    v->type = type;
    v->variant_id = str_dup_ver(variant_id);
    v->description = str_dup_ver(description);
    v->severity = str_dup_ver(severity);
    v->timestamp = (int64_t)time(NULL);
    v->blocked = blocked;
    return v;
}

void violation_free(Violation* v) {
    if (!v) return;
    free(v->variant_id);
    free(v->description);
    free(v->severity);
    free(v);
}

const char* violation_type_to_string(ViolationType type) {
    switch (type) {
        case VIOLATION_NO_PROOF: return "no_proof";
        case VIOLATION_TRIVIAL_PROOFS: return "trivial_proofs";
        case VIOLATION_EMPIRICAL_GAMING: return "empirical_gaming";
        case VIOLATION_NO_NOVELTY: return "no_novelty";
        case VIOLATION_SUSPICIOUS_PATTERN: return "suspicious_pattern";
        default: return "unknown";
    }
}

AntiHackChecker* antihack_checker_new(void) {
    AntiHackChecker* checker = (AntiHackChecker*)calloc(1, sizeof(AntiHackChecker));
    if (!checker) return NULL;

    checker->min_proof_complexity = 10;
    checker->max_empirical_formal_ratio = 1.5;
    checker->require_novel_capability = true;
    checker->min_novelty_score = 0.1;
    checker->max_trivial_proof_ratio = 0.5;
    checker->violation_capacity = 16;
    checker->violations = (Violation**)calloc(checker->violation_capacity, sizeof(Violation*));

    return checker;
}

void antihack_checker_free(AntiHackChecker* checker) {
    if (!checker) return;

    for (int i = 0; i < checker->violation_count; i++) {
        violation_free(checker->violations[i]);
    }
    free(checker->violations);
    free(checker);
}

static void add_violation(AntiHackChecker* checker, Violation* v) {
    if (!checker || !v) return;

    if (checker->violation_count >= checker->violation_capacity) {
        int new_cap = checker->violation_capacity * 2;
        Violation** new_arr = (Violation**)realloc(
            checker->violations, new_cap * sizeof(Violation*));
        if (!new_arr) return;
        checker->violations = new_arr;
        checker->violation_capacity = new_cap;
    }

    checker->violations[checker->violation_count++] = v;
}

AntiHackResult* antihack_checker_check(AntiHackChecker* checker,
                                        const char* variant_id,
                                        const AntiHackInput* input) {
    if (!checker || !input) return NULL;

    AntiHackResult* result = (AntiHackResult*)calloc(1, sizeof(AntiHackResult));
    if (!result) return NULL;

    Violation** local_violations = NULL;
    int local_count = 0;
    int local_cap = 8;
    local_violations = (Violation**)malloc(local_cap * sizeof(Violation*));

    /* Rule 1: No proof = no fitness */
    if (input->formal_success == 0 && input->total_specs > 0) {
        Violation* v = violation_new(VIOLATION_NO_PROOF, variant_id,
                                      "no successful formal proofs", "critical", true);
        if (v && local_count < local_cap) {
            local_violations[local_count++] = v;
            add_violation(checker, v);
        }
    }

    /* Rule 2: Empirical >> Formal = gaming signal */
    if (input->formal_success_rate > 0 && input->empirical_score > 0) {
        double ratio = input->empirical_score / input->formal_success_rate;
        if (ratio > checker->max_empirical_formal_ratio) {
            char desc[256];
            snprintf(desc, sizeof(desc),
                     "empirical/formal ratio %.2f exceeds threshold %.2f",
                     ratio, checker->max_empirical_formal_ratio);
            Violation* v = violation_new(VIOLATION_EMPIRICAL_GAMING, variant_id,
                                          desc, "high", true);
            if (v && local_count < local_cap) {
                local_violations[local_count++] = v;
                add_violation(checker, v);
            }
        }
    }

    /* Rule 3: Min difficulty threshold */
    if (input->avg_proof_complexity < checker->min_proof_complexity && input->formal_success > 0) {
        double trivial_ratio = (double)input->trivial_proof_count / input->formal_success;
        if (trivial_ratio > checker->max_trivial_proof_ratio) {
            char desc[256];
            snprintf(desc, sizeof(desc),
                     "%.0f%% of proofs are trivial (complexity < %d)",
                     trivial_ratio * 100, checker->min_proof_complexity);
            bool blocked = trivial_ratio > 0.8;
            Violation* v = violation_new(VIOLATION_TRIVIAL_PROOFS, variant_id,
                                          desc, "medium", blocked);
            if (v && local_count < local_cap) {
                local_violations[local_count++] = v;
                add_violation(checker, v);
            }
        }
    }

    /* Rule 4: Require novel capability */
    if (checker->require_novel_capability && input->novel_capability_count == 0 && input->generation > 0) {
        Violation* v = violation_new(VIOLATION_NO_NOVELTY, variant_id,
                                      "no novel capabilities demonstrated compared to parents",
                                      "medium", false);
        if (v && local_count < local_cap) {
            local_violations[local_count++] = v;
            add_violation(checker, v);
        }
    }

    /* Rule 5: Check novelty score */
    if (input->novelty_score < checker->min_novelty_score && input->generation > 0) {
        char desc[256];
        snprintf(desc, sizeof(desc),
                 "novelty score %.2f below minimum %.2f",
                 input->novelty_score, checker->min_novelty_score);
        Violation* v = violation_new(VIOLATION_NO_NOVELTY, variant_id, desc, "low", false);
        if (v && local_count < local_cap) {
            local_violations[local_count++] = v;
            add_violation(checker, v);
        }
    }

    /* Check for blocking violations */
    bool has_blocking = false;
    for (int i = 0; i < local_count; i++) {
        if (local_violations[i]->blocked) {
            has_blocking = true;
            break;
        }
    }

    result->passed = !has_blocking;
    result->blocked = has_blocking;
    result->violations = local_violations;
    result->violation_count = local_count;

    /* Build reason string */
    if (local_count == 0) {
        result->reason = str_dup_ver("all anti-hack checks passed");
    } else {
        char reason[1024] = "";
        if (has_blocking) {
            strcat(reason, "BLOCKED: ");
        }
        for (int i = 0; i < local_count && strlen(reason) < 900; i++) {
            if (i > 0) strcat(reason, "; ");
            strcat(reason, local_violations[i]->description);
        }
        result->reason = str_dup_ver(reason);
    }

    return result;
}

void antihack_result_free(AntiHackResult* result) {
    if (!result) return;
    /* Don't free violations - they're owned by checker */
    free(result->violations);
    free(result->reason);
    free(result);
}

Violation** antihack_checker_get_by_type(AntiHackChecker* checker,
                                          ViolationType type, int* out_count) {
    if (out_count) *out_count = 0;
    if (!checker) return NULL;

    /* Count matching */
    int count = 0;
    for (int i = 0; i < checker->violation_count; i++) {
        if (checker->violations[i]->type == type) count++;
    }

    if (count == 0) return NULL;

    Violation** result = (Violation**)malloc(count * sizeof(Violation*));
    if (!result) return NULL;

    int idx = 0;
    for (int i = 0; i < checker->violation_count; i++) {
        if (checker->violations[i]->type == type) {
            result[idx++] = checker->violations[i];
        }
    }

    if (out_count) *out_count = count;
    return result;
}

char** antihack_checker_get_blocked(AntiHackChecker* checker, int* out_count) {
    if (out_count) *out_count = 0;
    if (!checker) return NULL;

    /* Collect unique blocked variant IDs */
    char* seen[256];
    int seen_count = 0;

    for (int i = 0; i < checker->violation_count && seen_count < 256; i++) {
        Violation* v = checker->violations[i];
        if (!v->blocked) continue;

        bool found = false;
        for (int j = 0; j < seen_count; j++) {
            if (strcmp(seen[j], v->variant_id) == 0) {
                found = true;
                break;
            }
        }
        if (!found) {
            seen[seen_count++] = v->variant_id;
        }
    }

    if (seen_count == 0) return NULL;

    char** result = (char**)malloc(seen_count * sizeof(char*));
    if (!result) return NULL;

    for (int i = 0; i < seen_count; i++) {
        result[i] = str_dup_ver(seen[i]);
    }

    if (out_count) *out_count = seen_count;
    return result;
}

void antihack_checker_clear(AntiHackChecker* checker) {
    if (!checker) return;

    for (int i = 0; i < checker->violation_count; i++) {
        violation_free(checker->violations[i]);
    }
    checker->violation_count = 0;
}

AntiHackSummary* antihack_checker_summary(const AntiHackChecker* checker) {
    AntiHackSummary* summary = (AntiHackSummary*)calloc(1, sizeof(AntiHackSummary));
    if (!summary || !checker) return summary;

    summary->total_violations = checker->violation_count;

    for (int i = 0; i < checker->violation_count; i++) {
        Violation* v = checker->violations[i];
        if (v->blocked) summary->blocked_count++;

        switch (v->type) {
            case VIOLATION_NO_PROOF: summary->by_no_proof++; break;
            case VIOLATION_TRIVIAL_PROOFS: summary->by_trivial_proofs++; break;
            case VIOLATION_EMPIRICAL_GAMING: summary->by_empirical_gaming++; break;
            case VIOLATION_NO_NOVELTY: summary->by_no_novelty++; break;
            case VIOLATION_SUSPICIOUS_PATTERN: summary->by_suspicious_pattern++; break;
        }
    }

    return summary;
}

void antihack_summary_free(AntiHackSummary* summary) {
    free(summary);
}
