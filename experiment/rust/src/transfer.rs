//! Proof transfer capabilities for adapting proofs between similar specifications.
//!
//! Provides mechanisms for finding and adapting existing proofs to new but similar specs.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// DiffMagnitude represents the magnitude of changes between two specs.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum DiffMagnitude {
    Trivial,
    Minor,
    Major,
    Structural,
}

impl Default for DiffMagnitude {
    fn default() -> Self {
        DiffMagnitude::Trivial
    }
}

/// SpecDiff represents the differences between two specifications.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct SpecDiff {
    pub state_changed: bool,
    pub inv_changed: bool,
    pub goal_changed: bool,
    pub step_changed: bool,
    pub metric_changed: bool,
    #[serde(default)]
    pub changed_fields: Vec<String>,
    pub magnitude: DiffMagnitude,
    #[serde(default)]
    pub field_diffs: HashMap<String, FieldDiff>,
}

/// FieldDiff contains detailed information about a single field change.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct FieldDiff {
    pub field_name: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub old_value: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub new_value: Option<serde_json::Value>,
    pub tokens_added: i32,
    pub tokens_removed: i32,
    pub similarity: f64,
}

/// TransferResult contains the outcome of a proof transfer attempt.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct TransferResult {
    pub success: bool,
    #[serde(default)]
    pub source_proof_id: String,
    #[serde(default)]
    pub source_spec_id: String,
    pub similarity: f64,
    #[serde(default)]
    pub adapted_tactics: Vec<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub diff: Option<SpecDiff>,
    #[serde(default)]
    pub transfer_approach: String,
    pub confidence: f64,
    #[serde(default)]
    pub warnings: Vec<String>,
    #[serde(default)]
    pub adapted_lean_code: String,
}

/// TransferCandidate represents a potential source for proof transfer.
#[derive(Clone, Debug)]
pub struct TransferCandidate {
    pub proof_id: String,
    pub spec_id: String,
    pub similarity: f64,
    pub tactics: Vec<String>,
    pub lean_code: String,
    pub success: bool,
    pub diff: Option<SpecDiff>,
    pub match_reason: String,
}

impl TransferCandidate {
    pub fn new(proof_id: &str, spec_id: &str, similarity: f64) -> Self {
        TransferCandidate {
            proof_id: proof_id.to_string(),
            spec_id: spec_id.to_string(),
            similarity,
            tactics: Vec::new(),
            lean_code: String::new(),
            success: false,
            diff: None,
            match_reason: String::new(),
        }
    }
}

/// EngineConfig holds configuration for the proof transfer engine.
#[derive(Clone, Debug)]
pub struct EngineConfig {
    pub threshold: f64,
    pub max_candidates: usize,
}

impl Default for EngineConfig {
    fn default() -> Self {
        EngineConfig {
            threshold: 0.7,
            max_candidates: 10,
        }
    }
}

/// ProofTransferEngine handles proof adaptation between similar specifications.
pub struct ProofTransferEngine {
    pub threshold: f64,
    pub max_candidates: usize,
}

impl ProofTransferEngine {
    /// Create a new proof transfer engine with default threshold.
    pub fn new(threshold: f64) -> Self {
        let t = if threshold <= 0.0 { 0.7 } else { threshold };
        ProofTransferEngine {
            threshold: t,
            max_candidates: 10,
        }
    }

    /// Create a new engine with full configuration.
    pub fn with_config(config: EngineConfig) -> Self {
        let threshold = if config.threshold <= 0.0 { 0.7 } else { config.threshold };
        let max_candidates = if config.max_candidates == 0 { 10 } else { config.max_candidates };
        ProofTransferEngine {
            threshold,
            max_candidates,
        }
    }

    /// Set the similarity threshold.
    pub fn set_threshold(&mut self, threshold: f64) {
        if threshold > 0.0 && threshold <= 1.0 {
            self.threshold = threshold;
        }
    }

    /// Set the maximum number of candidates.
    pub fn set_max_candidates(&mut self, max: usize) {
        if max > 0 {
            self.max_candidates = max;
        }
    }

    /// Adapt a proof for a target specification.
    pub fn adapt_proof(&self, candidate: &TransferCandidate, diff: &SpecDiff) -> TransferResult {
        let mut result = TransferResult {
            success: false,
            source_proof_id: candidate.proof_id.clone(),
            source_spec_id: candidate.spec_id.clone(),
            similarity: candidate.similarity,
            diff: Some(diff.clone()),
            ..Default::default()
        };

        if candidate.tactics.is_empty() {
            result.warnings.push("source proof has no tactics".to_string());
            return result;
        }

        match diff.magnitude {
            DiffMagnitude::Trivial => {
                result.adapted_tactics = candidate.tactics.clone();
                result.transfer_approach = "direct_transfer".to_string();
                result.confidence = 0.95;
                result.success = true;
            }
            DiffMagnitude::Minor => {
                result.adapted_tactics = self.adapt_minor(&candidate.tactics, diff);
                result.transfer_approach = "adapt_tactics".to_string();
                result.confidence = 0.75;
                result.success = true;
            }
            DiffMagnitude::Major => {
                result.adapted_tactics = self.adapt_major(&candidate.tactics, diff);
                result.transfer_approach = "tactics_as_hints".to_string();
                result.confidence = 0.4;
                result.success = true;
                result.warnings.push("major changes detected, tactics are hints only".to_string());
            }
            DiffMagnitude::Structural => {
                result.adapted_tactics = candidate.tactics.clone();
                result.transfer_approach = "new_proof_required".to_string();
                result.confidence = 0.0;
                result.success = false;
                result.warnings.push("structural changes require new proof".to_string());
            }
        }

        // Adapt Lean code if available
        if !candidate.lean_code.is_empty() {
            result.adapted_lean_code = self.adapt_lean_code(&candidate.lean_code, diff);
        }

        result
    }

    /// Adapt tactics for minor changes.
    fn adapt_minor(&self, tactics: &[String], diff: &SpecDiff) -> Vec<String> {
        let mut adapted: Vec<String> = tactics.iter()
            .map(|t| {
                let mut tactic = t.clone();

                // Wrap in try block if relevant field changed
                if (diff.goal_changed || diff.inv_changed || diff.step_changed)
                    && !t.starts_with("try")
                    && !t.starts_with("--")
                {
                    tactic = format!("try {{ {} }}", t);
                }

                tactic
            })
            .collect();

        // Add retry variants
        adapted.push("try { assumption }".to_string());
        adapted.push("try { trivial }".to_string());

        adapted
    }

    /// Adapt tactics for major changes.
    fn adapt_major(&self, tactics: &[String], diff: &SpecDiff) -> Vec<String> {
        let mut adapted = tactics.to_vec();

        // Add generic fallback tactics
        if diff.goal_changed {
            adapted.push("-- Goal changed, consider these:".to_string());
            adapted.push("try { exact?; done }".to_string());
        }

        if diff.inv_changed {
            adapted.push("-- Invariant changed, consider these:".to_string());
            adapted.push("try { simp [*]; done }".to_string());
        }

        if diff.step_changed {
            adapted.push("-- Step function changed, consider these:".to_string());
            adapted.push("try { unfold_projs; simp; done }".to_string());
        }

        // Add exploratory tactics
        adapted.push("try { simp [*] }".to_string());
        adapted.push("try { omega }".to_string());
        adapted.push("try { decide }".to_string());
        adapted.push("try { ring }".to_string());

        adapted
    }

    /// Adapt Lean code for the target spec.
    fn adapt_lean_code(&self, code: &str, diff: &SpecDiff) -> String {
        match diff.magnitude {
            DiffMagnitude::Trivial => {
                format!("-- Adapted (trivial transfer)\n{}", code)
            }
            _ => {
                let mut adapted = format!("-- Adapted ({:?} transfer, may need adjustment)\n", diff.magnitude);
                if !diff.changed_fields.is_empty() {
                    adapted.push_str(&format!("-- Changed fields: {}\n", diff.changed_fields.join(", ")));
                }
                adapted.push_str(code);
                adapted
            }
        }
    }
}

impl Default for ProofTransferEngine {
    fn default() -> Self {
        Self::new(0.7)
    }
}

/// Compute the difference between two specs.
pub fn compute_spec_diff(
    old_state: &str,
    new_state: &str,
    old_inv: Option<&serde_json::Value>,
    new_inv: Option<&serde_json::Value>,
    old_goal: Option<&serde_json::Value>,
    new_goal: Option<&serde_json::Value>,
    old_step: Option<&serde_json::Value>,
    new_step: Option<&serde_json::Value>,
) -> SpecDiff {
    let mut diff = SpecDiff::default();

    // Check state type
    if old_state != new_state {
        diff.state_changed = true;
        diff.changed_fields.push("state".to_string());
        diff.field_diffs.insert("state".to_string(), FieldDiff {
            field_name: "state".to_string(),
            similarity: string_similarity(old_state, new_state),
            ..Default::default()
        });
    }

    // Check invariant
    if !json_equal(old_inv, new_inv) {
        diff.inv_changed = true;
        diff.changed_fields.push("inv".to_string());
        diff.field_diffs.insert("inv".to_string(), FieldDiff {
            field_name: "inv".to_string(),
            old_value: old_inv.cloned(),
            new_value: new_inv.cloned(),
            similarity: json_similarity(old_inv, new_inv),
            ..Default::default()
        });
    }

    // Check goal
    if !json_equal(old_goal, new_goal) {
        diff.goal_changed = true;
        diff.changed_fields.push("goal".to_string());
        diff.field_diffs.insert("goal".to_string(), FieldDiff {
            field_name: "goal".to_string(),
            old_value: old_goal.cloned(),
            new_value: new_goal.cloned(),
            similarity: json_similarity(old_goal, new_goal),
            ..Default::default()
        });
    }

    // Check step
    if !json_equal(old_step, new_step) {
        diff.step_changed = true;
        diff.changed_fields.push("step".to_string());
        diff.field_diffs.insert("step".to_string(), FieldDiff {
            field_name: "step".to_string(),
            old_value: old_step.cloned(),
            new_value: new_step.cloned(),
            similarity: json_similarity(old_step, new_step),
            ..Default::default()
        });
    }

    // Compute overall magnitude
    diff.magnitude = compute_magnitude(&diff);

    diff
}

/// Compute the magnitude of a diff.
fn compute_magnitude(diff: &SpecDiff) -> DiffMagnitude {
    // State type change is always structural
    if diff.state_changed {
        return DiffMagnitude::Structural;
    }

    // No changes
    if diff.changed_fields.is_empty() {
        return DiffMagnitude::Trivial;
    }

    // Calculate average similarity
    let total_sim: f64 = diff.field_diffs.values().map(|fd| fd.similarity).sum();
    let count = diff.field_diffs.len();
    let avg_sim = if count > 0 { total_sim / count as f64 } else { 1.0 };

    // Count significant changes
    let mut significant_changes = 0;
    if diff.inv_changed { significant_changes += 1; }
    if diff.goal_changed { significant_changes += 1; }
    if diff.step_changed { significant_changes += 1; }

    match (avg_sim, significant_changes) {
        (s, c) if s >= 0.9 && c <= 1 => DiffMagnitude::Trivial,
        (s, c) if s >= 0.7 && c <= 2 => DiffMagnitude::Minor,
        (s, _) if s >= 0.4 => DiffMagnitude::Major,
        _ => DiffMagnitude::Structural,
    }
}

/// Check if a diff is transferable.
pub fn is_transferable(diff: &SpecDiff) -> bool {
    matches!(diff.magnitude, DiffMagnitude::Trivial | DiffMagnitude::Minor)
}

/// Get suggested approach for a diff.
pub fn suggested_approach(diff: &SpecDiff) -> &'static str {
    match diff.magnitude {
        DiffMagnitude::Trivial => "direct_transfer",
        DiffMagnitude::Minor => "adapt_tactics",
        DiffMagnitude::Major => "tactics_as_hints",
        DiffMagnitude::Structural => "new_proof_required",
    }
}

/// Compare two JSON values for equality.
fn json_equal(a: Option<&serde_json::Value>, b: Option<&serde_json::Value>) -> bool {
    match (a, b) {
        (None, None) => true,
        (Some(va), Some(vb)) => va == vb,
        _ => false,
    }
}

/// Compute Jaccard similarity between two JSON values.
fn json_similarity(a: Option<&serde_json::Value>, b: Option<&serde_json::Value>) -> f64 {
    match (a, b) {
        (None, None) => 1.0,
        (None, Some(_)) | (Some(_), None) => 0.0,
        (Some(va), Some(vb)) => {
            if va == vb {
                return 1.0;
            }

            let tokens_a = tokenize(&va.to_string());
            let tokens_b = tokenize(&vb.to_string());

            if tokens_a.is_empty() && tokens_b.is_empty() {
                return 1.0;
            }
            if tokens_a.is_empty() || tokens_b.is_empty() {
                return 0.0;
            }

            let set_a: std::collections::HashSet<_> = tokens_a.iter().collect();
            let set_b: std::collections::HashSet<_> = tokens_b.iter().collect();

            let intersection = set_a.intersection(&set_b).count();
            let union = set_a.union(&set_b).count();

            if union == 0 { 0.0 } else { intersection as f64 / union as f64 }
        }
    }
}

/// Compute string similarity.
fn string_similarity(a: &str, b: &str) -> f64 {
    if a == b {
        return 1.0;
    }
    if a.is_empty() || b.is_empty() {
        return 0.0;
    }

    let set_a: std::collections::HashSet<_> = a.to_lowercase().chars().collect();
    let set_b: std::collections::HashSet<_> = b.to_lowercase().chars().collect();

    let intersection = set_a.intersection(&set_b).count();
    let union = set_a.union(&set_b).count();

    if union == 0 { 0.0 } else { intersection as f64 / union as f64 }
}

/// Tokenize a string for comparison.
fn tokenize(s: &str) -> Vec<String> {
    let mut tokens = Vec::new();
    let mut current = String::new();

    for c in s.chars() {
        if c.is_alphanumeric() {
            current.push(c.to_ascii_lowercase());
        } else if !current.is_empty() {
            tokens.push(current.clone());
            current.clear();
        }
    }

    if !current.is_empty() {
        tokens.push(current);
    }

    tokens
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_engine_defaults() {
        let engine = ProofTransferEngine::new(0.0);
        assert!((engine.threshold - 0.7).abs() < 0.001);
        assert_eq!(engine.max_candidates, 10);
    }

    #[test]
    fn test_engine_custom_threshold() {
        let engine = ProofTransferEngine::new(0.85);
        assert!((engine.threshold - 0.85).abs() < 0.001);
    }

    #[test]
    fn test_set_threshold_valid() {
        let mut engine = ProofTransferEngine::new(0.7);
        engine.set_threshold(0.9);
        assert!((engine.threshold - 0.9).abs() < 0.001);
    }

    #[test]
    fn test_set_threshold_invalid() {
        let mut engine = ProofTransferEngine::new(0.7);
        engine.set_threshold(-1.0);
        assert!((engine.threshold - 0.7).abs() < 0.001);
        engine.set_threshold(1.5);
        assert!((engine.threshold - 0.7).abs() < 0.001);
    }

    #[test]
    fn test_adapt_trivial() {
        let engine = ProofTransferEngine::new(0.7);
        let candidate = TransferCandidate {
            proof_id: "p1".to_string(),
            spec_id: "s1".to_string(),
            similarity: 0.95,
            tactics: vec!["simp".to_string(), "ring".to_string()],
            lean_code: String::new(),
            success: true,
            diff: None,
            match_reason: String::new(),
        };

        let diff = SpecDiff {
            magnitude: DiffMagnitude::Trivial,
            ..Default::default()
        };

        let result = engine.adapt_proof(&candidate, &diff);
        assert!(result.success);
        assert_eq!(result.transfer_approach, "direct_transfer");
        assert!(result.confidence > 0.9);
        assert_eq!(result.adapted_tactics, vec!["simp", "ring"]);
    }

    #[test]
    fn test_adapt_minor() {
        let engine = ProofTransferEngine::new(0.7);
        let candidate = TransferCandidate {
            proof_id: "p1".to_string(),
            spec_id: "s1".to_string(),
            similarity: 0.8,
            tactics: vec!["intro h".to_string(), "simp".to_string()],
            lean_code: String::new(),
            success: true,
            diff: None,
            match_reason: String::new(),
        };

        let diff = SpecDiff {
            goal_changed: true,
            changed_fields: vec!["goal".to_string()],
            magnitude: DiffMagnitude::Minor,
            ..Default::default()
        };

        let result = engine.adapt_proof(&candidate, &diff);
        assert!(result.success);
        assert_eq!(result.transfer_approach, "adapt_tactics");
        assert!(result.confidence >= 0.5 && result.confidence <= 0.9);
    }

    #[test]
    fn test_adapt_structural_fails() {
        let engine = ProofTransferEngine::new(0.7);
        let candidate = TransferCandidate {
            proof_id: "p1".to_string(),
            spec_id: "s1".to_string(),
            similarity: 0.4,
            tactics: vec!["simp".to_string()],
            lean_code: String::new(),
            success: true,
            diff: None,
            match_reason: String::new(),
        };

        let diff = SpecDiff {
            state_changed: true,
            magnitude: DiffMagnitude::Structural,
            ..Default::default()
        };

        let result = engine.adapt_proof(&candidate, &diff);
        assert!(!result.success);
        assert_eq!(result.transfer_approach, "new_proof_required");
        assert!(!result.warnings.is_empty());
    }

    #[test]
    fn test_diff_identical_specs() {
        let diff = compute_spec_diff("Nat", "Nat", None, None, None, None, None, None);
        assert_eq!(diff.magnitude, DiffMagnitude::Trivial);
        assert!(!diff.state_changed);
        assert!(diff.changed_fields.is_empty());
    }

    #[test]
    fn test_diff_state_change_structural() {
        let diff = compute_spec_diff("Nat", "Int", None, None, None, None, None, None);
        assert_eq!(diff.magnitude, DiffMagnitude::Structural);
        assert!(diff.state_changed);
    }

    #[test]
    fn test_is_transferable() {
        assert!(is_transferable(&SpecDiff { magnitude: DiffMagnitude::Trivial, ..Default::default() }));
        assert!(is_transferable(&SpecDiff { magnitude: DiffMagnitude::Minor, ..Default::default() }));
        assert!(!is_transferable(&SpecDiff { magnitude: DiffMagnitude::Major, ..Default::default() }));
        assert!(!is_transferable(&SpecDiff { magnitude: DiffMagnitude::Structural, ..Default::default() }));
    }

    #[test]
    fn test_suggested_approach() {
        assert_eq!(suggested_approach(&SpecDiff { magnitude: DiffMagnitude::Trivial, ..Default::default() }), "direct_transfer");
        assert_eq!(suggested_approach(&SpecDiff { magnitude: DiffMagnitude::Minor, ..Default::default() }), "adapt_tactics");
        assert_eq!(suggested_approach(&SpecDiff { magnitude: DiffMagnitude::Major, ..Default::default() }), "tactics_as_hints");
        assert_eq!(suggested_approach(&SpecDiff { magnitude: DiffMagnitude::Structural, ..Default::default() }), "new_proof_required");
    }

    #[test]
    fn test_no_tactics_warning() {
        let engine = ProofTransferEngine::new(0.7);
        let candidate = TransferCandidate {
            proof_id: "p1".to_string(),
            spec_id: "s1".to_string(),
            similarity: 0.9,
            tactics: vec![],
            lean_code: String::new(),
            success: true,
            diff: None,
            match_reason: String::new(),
        };

        let diff = SpecDiff::default();
        let result = engine.adapt_proof(&candidate, &diff);
        assert!(!result.success);
        assert!(result.warnings.iter().any(|w| w.contains("no tactics")));
    }
}
