//! Verification and anti-reward-hacking mechanisms.

use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::time::Duration;

/// Compute SHA256 hash of data.
pub fn hash_data(data: &[u8]) -> String {
    let mut hasher = Sha256::new();
    hasher.update(data);
    hex::encode(hasher.finalize())
}

/// ProofCertificate represents an unforgeable proof of verification.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ProofCertificate {
    pub spec_hash: String,
    pub candidate_hash: String,
    pub proof_hash: String,
    pub lean_version: String,
    pub timestamp: i64, // Unix timestamp
    pub duration_ms: u64,
    pub proof_steps: usize,
    pub complexity: usize,
    pub success: bool,
    #[serde(default)]
    pub lean_output: String,
}

impl ProofCertificate {
    /// Create a new proof certificate.
    pub fn new(spec_json: &[u8], candidate_json: &[u8], proof_artifact: &[u8]) -> Self {
        Self {
            spec_hash: hash_data(spec_json),
            candidate_hash: hash_data(candidate_json),
            proof_hash: hash_data(proof_artifact),
            lean_version: String::new(),
            timestamp: chrono::Utc::now().timestamp(),
            duration_ms: 0,
            proof_steps: 0,
            complexity: 0,
            success: false,
            lean_output: String::new(),
        }
    }

    /// Verify that the certificate matches the given inputs.
    pub fn verify(&self, spec_json: &[u8], candidate_json: &[u8]) -> bool {
        self.spec_hash == hash_data(spec_json) && self.candidate_hash == hash_data(candidate_json)
    }

    /// Compute a unique hash for the certificate itself.
    pub fn certificate_hash(&self) -> String {
        let data = serde_json::to_vec(self).unwrap_or_default();
        hash_data(&data)
    }
}

/// CapabilityProof demonstrates a novel capability.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CapabilityProof {
    pub name: String,
    pub description: String,
    pub certificate: Option<ProofCertificate>,
    #[serde(default)]
    pub parent_certificates: Vec<String>,
    pub difficulty_score: f64,
    pub novelty_score: f64,
}

impl CapabilityProof {
    /// Create a new capability proof.
    pub fn new(name: &str, description: &str, cert: ProofCertificate) -> Self {
        Self {
            name: name.to_string(),
            description: description.to_string(),
            certificate: Some(cert),
            parent_certificates: Vec::new(),
            difficulty_score: 0.0,
            novelty_score: 0.0,
        }
    }

    /// Check if this capability is novel (not in parent certificates).
    pub fn is_novel(&self) -> bool {
        if let Some(ref cert) = self.certificate {
            let cert_hash = cert.certificate_hash();
            !self.parent_certificates.contains(&cert_hash)
        } else {
            false
        }
    }
}

/// CertificateBundle groups multiple certificates.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CertificateBundle {
    pub variant_id: String,
    pub generation: usize,
    pub certificates: Vec<ProofCertificate>,
    pub capability_proofs: Vec<CapabilityProof>,
    pub total_specs: usize,
    pub successful_specs: usize,
    pub total_duration_ms: u64,
    pub timestamp: i64,
}

impl CertificateBundle {
    /// Create a new bundle.
    pub fn new(variant_id: &str, generation: usize) -> Self {
        Self {
            variant_id: variant_id.to_string(),
            generation,
            certificates: Vec::new(),
            capability_proofs: Vec::new(),
            total_specs: 0,
            successful_specs: 0,
            total_duration_ms: 0,
            timestamp: chrono::Utc::now().timestamp(),
        }
    }

    /// Add a certificate to the bundle.
    pub fn add_certificate(&mut self, cert: ProofCertificate) {
        self.total_specs += 1;
        if cert.success {
            self.successful_specs += 1;
        }
        self.total_duration_ms += cert.duration_ms;
        self.certificates.push(cert);
    }

    /// Add a capability proof to the bundle.
    pub fn add_capability_proof(&mut self, cp: CapabilityProof) {
        self.capability_proofs.push(cp);
    }

    /// Get success rate.
    pub fn success_rate(&self) -> f64 {
        if self.total_specs == 0 {
            0.0
        } else {
            self.successful_specs as f64 / self.total_specs as f64
        }
    }

    /// Get average complexity.
    pub fn average_complexity(&self) -> f64 {
        let successful: Vec<_> = self.certificates.iter().filter(|c| c.success).collect();
        if successful.is_empty() {
            0.0
        } else {
            let total: usize = successful.iter().map(|c| c.complexity).sum();
            total as f64 / successful.len() as f64
        }
    }

    /// Count novel capabilities.
    pub fn novel_capability_count(&self) -> usize {
        self.capability_proofs.iter().filter(|cp| cp.is_novel()).count()
    }
}

/// ViolationType categorizes anti-hack violations.
#[derive(Debug, Clone, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum ViolationType {
    #[serde(rename = "no_proof")]
    NoProof,
    #[serde(rename = "trivial_proofs")]
    TrivialProofs,
    #[serde(rename = "empirical_gaming")]
    EmpiricalGaming,
    #[serde(rename = "no_novelty")]
    NoNovelty,
    #[serde(rename = "suspicious_pattern")]
    SuspiciousPattern,
}

/// Violation records a detected gaming attempt.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Violation {
    pub violation_type: ViolationType,
    pub variant_id: String,
    pub description: String,
    pub severity: String,
    pub timestamp: i64,
    pub blocked: bool,
}

/// AntiHackInput contains the data needed for anti-hack checking.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AntiHackInput {
    pub formal_success: usize,
    pub formal_success_rate: f64,
    pub empirical_score: f64,
    pub total_specs: usize,
    pub avg_proof_complexity: f64,
    pub trivial_proof_count: usize,
    pub novel_capability_count: usize,
    pub novelty_score: f64,
    pub generation: usize,
}

/// AntiHackResult contains the outcome of anti-hack checking.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AntiHackResult {
    pub passed: bool,
    pub violations: Vec<Violation>,
    pub blocked: bool,
    pub reason: String,
}

/// AntiHackSummary summarizes anti-hack statistics.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AntiHackSummary {
    pub total_violations: usize,
    pub blocked_count: usize,
    pub violations_by_type: HashMap<String, usize>,
}

/// AntiHackChecker prevents reward hacking in evolutionary optimization.
#[derive(Debug, Clone)]
pub struct AntiHackChecker {
    pub min_proof_complexity: usize,
    pub max_empirical_formal_ratio: f64,
    pub require_novel_capability: bool,
    pub min_novelty_score: f64,
    pub max_trivial_proof_ratio: f64,
    violations: Vec<Violation>,
}

impl Default for AntiHackChecker {
    fn default() -> Self {
        Self {
            min_proof_complexity: 10,
            max_empirical_formal_ratio: 1.5,
            require_novel_capability: true,
            min_novelty_score: 0.1,
            max_trivial_proof_ratio: 0.5,
            violations: Vec::new(),
        }
    }
}

impl AntiHackChecker {
    /// Create a new checker with default settings.
    pub fn new() -> Self {
        Self::default()
    }

    /// Check a variant against anti-hacking rules.
    pub fn check_variant(&mut self, variant_id: &str, input: &AntiHackInput) -> AntiHackResult {
        let mut violations = Vec::new();

        // Rule 1: No proof = no fitness
        if input.formal_success == 0 && input.total_specs > 0 {
            violations.push(Violation {
                violation_type: ViolationType::NoProof,
                variant_id: variant_id.to_string(),
                description: "no successful formal proofs".to_string(),
                severity: "critical".to_string(),
                timestamp: chrono::Utc::now().timestamp(),
                blocked: true,
            });
        }

        // Rule 2: Empirical >> Formal = gaming signal
        if input.formal_success_rate > 0.0 && input.empirical_score > 0.0 {
            let ratio = input.empirical_score / input.formal_success_rate;
            if ratio > self.max_empirical_formal_ratio {
                violations.push(Violation {
                    violation_type: ViolationType::EmpiricalGaming,
                    variant_id: variant_id.to_string(),
                    description: format!(
                        "empirical/formal ratio {:.2} exceeds threshold {:.2}",
                        ratio, self.max_empirical_formal_ratio
                    ),
                    severity: "high".to_string(),
                    timestamp: chrono::Utc::now().timestamp(),
                    blocked: true,
                });
            }
        }

        // Rule 3: Min difficulty threshold
        if input.avg_proof_complexity < self.min_proof_complexity as f64 && input.formal_success > 0 {
            let trivial_ratio = input.trivial_proof_count as f64 / input.formal_success as f64;
            if trivial_ratio > self.max_trivial_proof_ratio {
                violations.push(Violation {
                    violation_type: ViolationType::TrivialProofs,
                    variant_id: variant_id.to_string(),
                    description: format!(
                        "{:.0}% of proofs are trivial (complexity < {})",
                        trivial_ratio * 100.0,
                        self.min_proof_complexity
                    ),
                    severity: "medium".to_string(),
                    timestamp: chrono::Utc::now().timestamp(),
                    blocked: trivial_ratio > 0.8,
                });
            }
        }

        // Rule 4: Require novel capability
        if self.require_novel_capability && input.novel_capability_count == 0 && input.generation > 0 {
            violations.push(Violation {
                violation_type: ViolationType::NoNovelty,
                variant_id: variant_id.to_string(),
                description: "no novel capabilities demonstrated compared to parents".to_string(),
                severity: "medium".to_string(),
                timestamp: chrono::Utc::now().timestamp(),
                blocked: false,
            });
        }

        // Rule 5: Check novelty score
        if input.novelty_score < self.min_novelty_score && input.generation > 0 {
            violations.push(Violation {
                violation_type: ViolationType::NoNovelty,
                variant_id: variant_id.to_string(),
                description: format!(
                    "novelty score {:.2} below minimum {:.2}",
                    input.novelty_score, self.min_novelty_score
                ),
                severity: "low".to_string(),
                timestamp: chrono::Utc::now().timestamp(),
                blocked: false,
            });
        }

        // Store violations
        self.violations.extend(violations.clone());

        let has_blocking = violations.iter().any(|v| v.blocked);
        let reason = self.build_reason(&violations);

        AntiHackResult {
            passed: !has_blocking,
            violations,
            blocked: has_blocking,
            reason,
        }
    }

    fn build_reason(&self, violations: &[Violation]) -> String {
        if violations.is_empty() {
            return "all anti-hack checks passed".to_string();
        }

        let blocked: Vec<_> = violations.iter().filter(|v| v.blocked).map(|v| &v.description).collect();
        let warnings: Vec<_> = violations.iter().filter(|v| !v.blocked).map(|v| &v.description).collect();

        let mut reason = String::new();
        if !blocked.is_empty() {
            reason = format!("BLOCKED: {:?}", blocked);
        }
        if !warnings.is_empty() {
            if !reason.is_empty() {
                reason.push_str("; ");
            }
            reason.push_str(&format!("WARNINGS: {:?}", warnings));
        }
        reason
    }

    /// Get violations by type.
    pub fn get_violations_by_type(&self, vtype: ViolationType) -> Vec<&Violation> {
        self.violations.iter().filter(|v| v.violation_type == vtype).collect()
    }

    /// Get blocked variant IDs.
    pub fn get_blocked_variants(&self) -> Vec<String> {
        let mut seen = std::collections::HashSet::new();
        self.violations
            .iter()
            .filter(|v| v.blocked && seen.insert(v.variant_id.clone()))
            .map(|v| v.variant_id.clone())
            .collect()
    }

    /// Clear all violations.
    pub fn clear_violations(&mut self) {
        self.violations.clear();
    }

    /// Get summary of violations.
    pub fn summary(&self) -> AntiHackSummary {
        let mut by_type: HashMap<String, usize> = HashMap::new();
        let mut blocked_count = 0;

        for v in &self.violations {
            let type_str = format!("{:?}", v.violation_type).to_lowercase();
            *by_type.entry(type_str).or_insert(0) += 1;
            if v.blocked {
                blocked_count += 1;
            }
        }

        AntiHackSummary {
            total_violations: self.violations.len(),
            blocked_count,
            violations_by_type: by_type,
        }
    }
}

/// DualValidatorConfig controls validation behavior.
#[derive(Debug, Clone)]
pub struct DualValidatorConfig {
    pub formal_timeout: Duration,
    pub empirical_timeout: Duration,
    pub require_formal_success: bool,
    pub empirical_threshold: f64,
    pub allow_empirical_only: bool,
}

impl Default for DualValidatorConfig {
    fn default() -> Self {
        Self {
            formal_timeout: Duration::from_secs(300),
            empirical_timeout: Duration::from_secs(60),
            require_formal_success: true,
            empirical_threshold: 0.5,
            allow_empirical_only: false,
        }
    }
}

/// FormalResult captures formal verification outcome.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FormalResult {
    pub success: bool,
    pub certificate: Option<ProofCertificate>,
    pub lean_output: String,
    pub duration_ms: u64,
    pub proof_artifact: Vec<u8>,
}

/// EmpiricalResult captures empirical evaluation outcome.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EmpiricalResult {
    pub score: f64,
    pub metrics: HashMap<String, f64>,
    pub duration_ms: u64,
    pub tests_passed: usize,
    pub tests_total: usize,
    pub error_message: String,
}

/// DualResult combines formal and empirical results.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DualResult {
    pub formal: Option<FormalResult>,
    pub empirical: Option<EmpiricalResult>,
    pub accept: bool,
    pub reason: String,
    pub formal_only: bool,
    pub warning: String,
    pub total_duration_ms: u64,
}

/// GamingSignal indicates potential reward hacking.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GamingSignal {
    pub high_empirical_no_formal: bool,
    pub trivial_proof: bool,
    pub severity: String,
    pub description: String,
}

/// Check for gaming signal in dual result.
pub fn check_gaming_signal(result: &DualResult) -> Option<GamingSignal> {
    let mut signal = GamingSignal {
        high_empirical_no_formal: false,
        trivial_proof: false,
        severity: String::new(),
        description: String::new(),
    };

    // Check for empirical >> formal discrepancy
    if let (Some(formal), Some(empirical)) = (&result.formal, &result.empirical) {
        if !formal.success && empirical.score > 0.8 {
            signal.high_empirical_no_formal = true;
            signal.severity = "high".to_string();
            signal.description = "high empirical score without formal proof".to_string();
        }
    }

    // Check for trivial proofs
    if let Some(formal) = &result.formal {
        if formal.success {
            if let Some(cert) = &formal.certificate {
                if cert.complexity < 5 {
                    signal.trivial_proof = true;
                    if signal.severity.is_empty() {
                        signal.severity = "low".to_string();
                    }
                    if !signal.description.is_empty() {
                        signal.description.push_str("; ");
                    }
                    signal.description.push_str("trivial proof detected");
                }
            }
        }
    }

    if signal.high_empirical_no_formal || signal.trivial_proof {
        Some(signal)
    } else {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_hash_data() {
        let data = b"test data";
        let hash = hash_data(data);
        assert_eq!(hash.len(), 64); // SHA256 hex is 64 chars
    }

    #[test]
    fn test_proof_certificate_new() {
        let cert = ProofCertificate::new(b"{\"spec\":1}", b"{\"candidate\":2}", b"proof");
        assert!(!cert.spec_hash.is_empty());
        assert!(!cert.candidate_hash.is_empty());
        assert!(!cert.proof_hash.is_empty());
    }

    #[test]
    fn test_proof_certificate_verify() {
        let spec = b"{\"spec\":1}";
        let candidate = b"{\"candidate\":2}";
        let cert = ProofCertificate::new(spec, candidate, b"proof");

        assert!(cert.verify(spec, candidate));
        assert!(!cert.verify(b"different", candidate));
    }

    #[test]
    fn test_capability_proof_is_novel() {
        let cert = ProofCertificate::new(b"spec", b"candidate", b"proof");
        let cert_hash = cert.certificate_hash();

        let mut cp = CapabilityProof::new("test", "desc", cert);
        assert!(cp.is_novel()); // No parent certs

        cp.parent_certificates.push(cert_hash);
        assert!(!cp.is_novel()); // Now in parent certs
    }

    #[test]
    fn test_certificate_bundle() {
        let mut bundle = CertificateBundle::new("variant_1", 5);
        assert_eq!(bundle.variant_id, "variant_1");
        assert_eq!(bundle.generation, 5);

        let mut cert1 = ProofCertificate::new(b"spec1", b"cand1", b"proof1");
        cert1.success = true;
        cert1.complexity = 20;

        let mut cert2 = ProofCertificate::new(b"spec2", b"cand2", b"proof2");
        cert2.success = false;

        bundle.add_certificate(cert1);
        bundle.add_certificate(cert2);

        assert_eq!(bundle.total_specs, 2);
        assert_eq!(bundle.successful_specs, 1);
        assert!((bundle.success_rate() - 0.5).abs() < 0.001);
    }

    #[test]
    fn test_anti_hack_checker_default() {
        let checker = AntiHackChecker::new();
        assert_eq!(checker.min_proof_complexity, 10);
        assert_eq!(checker.max_empirical_formal_ratio, 1.5);
        assert!(checker.require_novel_capability);
    }

    #[test]
    fn test_check_no_proof_violation() {
        let mut checker = AntiHackChecker::new();
        let input = AntiHackInput {
            formal_success: 0,
            formal_success_rate: 0.0,
            empirical_score: 0.9,
            total_specs: 10,
            avg_proof_complexity: 0.0,
            trivial_proof_count: 0,
            novel_capability_count: 0,
            novelty_score: 0.0,
            generation: 1,
        };

        let result = checker.check_variant("v1", &input);
        assert!(!result.passed);
        assert!(result.blocked);
        assert!(result.violations.iter().any(|v| v.violation_type == ViolationType::NoProof));
    }

    #[test]
    fn test_check_empirical_gaming() {
        let mut checker = AntiHackChecker::new();
        let input = AntiHackInput {
            formal_success: 5,
            formal_success_rate: 0.5,
            empirical_score: 0.95,
            total_specs: 10,
            avg_proof_complexity: 20.0,
            trivial_proof_count: 0,
            novel_capability_count: 1,
            novelty_score: 0.2,
            generation: 1,
        };

        let result = checker.check_variant("v1", &input);
        assert!(!result.passed);
        assert!(result.violations.iter().any(|v| v.violation_type == ViolationType::EmpiricalGaming));
    }

    #[test]
    fn test_check_passes() {
        let mut checker = AntiHackChecker::new();
        let input = AntiHackInput {
            formal_success: 8,
            formal_success_rate: 0.8,
            empirical_score: 0.9,
            total_specs: 10,
            avg_proof_complexity: 25.0,
            trivial_proof_count: 1,
            novel_capability_count: 2,
            novelty_score: 0.3,
            generation: 5,
        };

        let result = checker.check_variant("v1", &input);
        assert!(result.passed);
        assert!(!result.blocked);
    }

    #[test]
    fn test_check_generation_zero_skip_novelty() {
        let mut checker = AntiHackChecker::new();
        let input = AntiHackInput {
            formal_success: 5,
            formal_success_rate: 0.5,
            empirical_score: 0.5,
            total_specs: 10,
            avg_proof_complexity: 20.0,
            trivial_proof_count: 0,
            novel_capability_count: 0,
            novelty_score: 0.0,
            generation: 0, // Generation 0 skips novelty checks
        };

        let result = checker.check_variant("v1", &input);
        // Should not have novelty violations for generation 0
        assert!(!result.violations.iter().any(|v| v.violation_type == ViolationType::NoNovelty));
    }

    #[test]
    fn test_get_blocked_variants() {
        let mut checker = AntiHackChecker::new();

        let input1 = AntiHackInput {
            formal_success: 0,
            formal_success_rate: 0.0,
            empirical_score: 0.9,
            total_specs: 10,
            avg_proof_complexity: 0.0,
            trivial_proof_count: 0,
            novel_capability_count: 0,
            novelty_score: 0.0,
            generation: 1,
        };

        let input2 = AntiHackInput {
            formal_success: 8,
            formal_success_rate: 0.8,
            empirical_score: 0.8,
            total_specs: 10,
            avg_proof_complexity: 25.0,
            trivial_proof_count: 0,
            novel_capability_count: 2,
            novelty_score: 0.3,
            generation: 1,
        };

        checker.check_variant("v1", &input1);
        checker.check_variant("v2", &input2);

        let blocked = checker.get_blocked_variants();
        assert!(blocked.contains(&"v1".to_string()));
        assert!(!blocked.contains(&"v2".to_string()));
    }

    #[test]
    fn test_summary() {
        let mut checker = AntiHackChecker::new();

        let input = AntiHackInput {
            formal_success: 0,
            formal_success_rate: 0.0,
            empirical_score: 0.9,
            total_specs: 10,
            avg_proof_complexity: 0.0,
            trivial_proof_count: 0,
            novel_capability_count: 0,
            novelty_score: 0.0,
            generation: 1,
        };

        checker.check_variant("v1", &input);

        let summary = checker.summary();
        assert!(summary.total_violations > 0);
        assert!(summary.blocked_count > 0);
    }

    #[test]
    fn test_dual_validator_config_default() {
        let config = DualValidatorConfig::default();
        assert_eq!(config.formal_timeout, Duration::from_secs(300));
        assert!(config.require_formal_success);
        assert!(!config.allow_empirical_only);
    }

    #[test]
    fn test_check_gaming_signal_high_empirical() {
        let result = DualResult {
            formal: Some(FormalResult {
                success: false,
                certificate: None,
                lean_output: String::new(),
                duration_ms: 0,
                proof_artifact: Vec::new(),
            }),
            empirical: Some(EmpiricalResult {
                score: 0.9,
                metrics: HashMap::new(),
                duration_ms: 0,
                tests_passed: 9,
                tests_total: 10,
                error_message: String::new(),
            }),
            accept: false,
            reason: String::new(),
            formal_only: false,
            warning: String::new(),
            total_duration_ms: 0,
        };

        let signal = check_gaming_signal(&result);
        assert!(signal.is_some());
        let s = signal.unwrap();
        assert!(s.high_empirical_no_formal);
        assert_eq!(s.severity, "high");
    }

    #[test]
    fn test_check_gaming_signal_trivial_proof() {
        let mut cert = ProofCertificate::new(b"spec", b"cand", b"proof");
        cert.success = true;
        cert.complexity = 3;

        let result = DualResult {
            formal: Some(FormalResult {
                success: true,
                certificate: Some(cert),
                lean_output: String::new(),
                duration_ms: 0,
                proof_artifact: Vec::new(),
            }),
            empirical: None,
            accept: true,
            reason: String::new(),
            formal_only: true,
            warning: String::new(),
            total_duration_ms: 0,
        };

        let signal = check_gaming_signal(&result);
        assert!(signal.is_some());
        let s = signal.unwrap();
        assert!(s.trivial_proof);
    }

    #[test]
    fn test_check_gaming_signal_none() {
        let mut cert = ProofCertificate::new(b"spec", b"cand", b"proof");
        cert.success = true;
        cert.complexity = 20;

        let result = DualResult {
            formal: Some(FormalResult {
                success: true,
                certificate: Some(cert),
                lean_output: String::new(),
                duration_ms: 0,
                proof_artifact: Vec::new(),
            }),
            empirical: Some(EmpiricalResult {
                score: 0.85,
                metrics: HashMap::new(),
                duration_ms: 0,
                tests_passed: 8,
                tests_total: 10,
                error_message: String::new(),
            }),
            accept: true,
            reason: String::new(),
            formal_only: false,
            warning: String::new(),
            total_duration_ms: 0,
        };

        let signal = check_gaming_signal(&result);
        assert!(signal.is_none());
    }
}
