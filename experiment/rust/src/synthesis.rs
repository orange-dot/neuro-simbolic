//! CEGIS (Counterexample-Guided Inductive Synthesis) and repair engine.

use serde::{Deserialize, Serialize};
use serde_json::{json, Value};
use std::collections::{HashMap, HashSet};
use std::time::{Duration, Instant};

/// Repair category classifies repair actions.
#[derive(Debug, Clone, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum RepairCategory {
    #[serde(rename = "operator_replace")]
    OperatorReplace,
    #[serde(rename = "guard_add")]
    GuardAdd,
    #[serde(rename = "term_replace")]
    TermReplace,
    #[serde(rename = "structural_change")]
    StructuralChange,
    #[serde(rename = "bound_adjust")]
    BoundAdjust,
}

/// Diagnostic category from Lean verification.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub enum DiagnosticCategory {
    #[serde(rename = "tactic_failed")]
    TacticFailed,
    #[serde(rename = "goal_not_proved")]
    GoalNotProved,
    #[serde(rename = "type_mismatch")]
    TypeMismatch,
    #[serde(rename = "unknown_identifier")]
    UnknownIdentifier,
    #[serde(rename = "other")]
    Other,
}

/// Enhanced diagnostic from verification.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Diagnostic {
    pub category: DiagnosticCategory,
    pub message: String,
    #[serde(default)]
    pub line: usize,
    #[serde(default)]
    pub column: usize,
}

/// Repair action represents a single repair action.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RepairAction {
    pub name: String,
    pub description: String,
    pub confidence: f64,
    pub category: RepairCategory,
    #[serde(skip)]
    apply_fn: Option<fn(&Value) -> Value>,
}

impl RepairAction {
    /// Create a new repair action.
    pub fn new(name: &str, description: &str, confidence: f64, category: RepairCategory) -> Self {
        Self {
            name: name.to_string(),
            description: description.to_string(),
            confidence,
            category,
            apply_fn: None,
        }
    }

    /// Set the apply function.
    pub fn with_apply_fn(mut self, f: fn(&Value) -> Value) -> Self {
        self.apply_fn = Some(f);
        self
    }

    /// Apply the repair action to a candidate.
    pub fn apply(&self, candidate: &Value) -> Value {
        if let Some(f) = self.apply_fn {
            f(candidate)
        } else {
            candidate.clone()
        }
    }
}

/// Repair strategy trait.
pub trait RepairStrategy: Send + Sync {
    /// Get the strategy name.
    fn name(&self) -> &str;

    /// Check if this strategy applies to the given diagnostics.
    fn applicable(&self, diagnostics: &[Diagnostic]) -> bool;

    /// Generate repair actions.
    fn generate_repairs(&self, candidate: &Value, diagnostics: &[Diagnostic]) -> Vec<RepairAction>;
}

/// Operator replace strategy.
pub struct OperatorReplaceStrategy;

impl RepairStrategy for OperatorReplaceStrategy {
    fn name(&self) -> &str {
        "operator_replace"
    }

    fn applicable(&self, diagnostics: &[Diagnostic]) -> bool {
        diagnostics.iter().any(|d| {
            matches!(
                d.category,
                DiagnosticCategory::TacticFailed | DiagnosticCategory::GoalNotProved
            )
        })
    }

    fn generate_repairs(&self, candidate: &Value, _diagnostics: &[Diagnostic]) -> Vec<RepairAction> {
        let mut repairs = Vec::new();
        let candidate_str = candidate.to_string();

        let replacements = [
            ("add", "sub", 0.3),
            ("sub", "add", 0.3),
            ("mul", "div", 0.2),
            ("div", "mul", 0.2),
            ("le", "lt", 0.4),
            ("lt", "le", 0.4),
            ("ge", "gt", 0.4),
            ("gt", "ge", 0.4),
            ("pred", "succ", 0.3),
            ("succ", "pred", 0.3),
        ];

        for (from, to, confidence) in replacements {
            let search_key = format!("\"{}\"", from);
            if candidate_str.contains(&search_key) {
                let name = format!("replace_{}_with_{}", from, to);
                let desc = format!("Replace {} operator with {}", from, to);
                repairs.push(RepairAction::new(&name, &desc, confidence, RepairCategory::OperatorReplace));
            }
        }

        repairs
    }
}

/// Guard add strategy.
pub struct GuardAddStrategy;

impl RepairStrategy for GuardAddStrategy {
    fn name(&self) -> &str {
        "guard_add"
    }

    fn applicable(&self, diagnostics: &[Diagnostic]) -> bool {
        diagnostics
            .iter()
            .any(|d| d.category == DiagnosticCategory::GoalNotProved)
    }

    fn generate_repairs(&self, _candidate: &Value, _diagnostics: &[Diagnostic]) -> Vec<RepairAction> {
        let guards = [
            ("s > 0", 0.4),
            ("s <= 0 (goal check)", 0.3),
            ("s != 0", 0.35),
        ];

        guards
            .iter()
            .map(|(desc, confidence)| {
                RepairAction::new(
                    &format!("add_guard_{}", desc),
                    &format!("Add guard condition: {}", desc),
                    *confidence,
                    RepairCategory::GuardAdd,
                )
            })
            .collect()
    }
}

/// Term modify strategy.
pub struct TermModifyStrategy;

impl RepairStrategy for TermModifyStrategy {
    fn name(&self) -> &str {
        "term_modify"
    }

    fn applicable(&self, _diagnostics: &[Diagnostic]) -> bool {
        true // Always applicable
    }

    fn generate_repairs(&self, _candidate: &Value, _diagnostics: &[Diagnostic]) -> Vec<RepairAction> {
        vec![
            RepairAction::new("wrap_pred", "Wrap expression in pred", 0.25, RepairCategory::TermReplace),
            RepairAction::new("wrap_succ", "Wrap expression in succ", 0.25, RepairCategory::TermReplace),
        ]
    }
}

/// Bound adjust strategy.
pub struct BoundAdjustStrategy;

impl RepairStrategy for BoundAdjustStrategy {
    fn name(&self) -> &str {
        "bound_adjust"
    }

    fn applicable(&self, diagnostics: &[Diagnostic]) -> bool {
        diagnostics.iter().any(|d| {
            let msg = d.message.to_lowercase();
            msg.contains("bound") || msg.contains("less") || msg.contains("greater")
        })
    }

    fn generate_repairs(&self, candidate: &Value, _diagnostics: &[Diagnostic]) -> Vec<RepairAction> {
        let mut repairs = Vec::new();
        let candidate_str = candidate.to_string();

        let adjustments = [
            ("{\"nat\":0}", "{\"nat\":1}", 0.3),
            ("{\"nat\":1}", "{\"nat\":0}", 0.3),
            ("{\"nat\":1}", "{\"nat\":2}", 0.2),
        ];

        for (from, to, confidence) in adjustments {
            if candidate_str.contains(from) {
                repairs.push(RepairAction::new(
                    &format!("adjust_{}_to_{}", from, to),
                    &format!("Adjust constant {} to {}", from, to),
                    confidence,
                    RepairCategory::BoundAdjust,
                ));
            }
        }

        repairs
    }
}

/// Repair engine generates repair actions based on verification diagnostics.
pub struct RepairEngine {
    strategies: Vec<Box<dyn RepairStrategy>>,
    max_repairs: usize,
}

impl Default for RepairEngine {
    fn default() -> Self {
        Self::new()
    }
}

impl RepairEngine {
    /// Create a new repair engine with default strategies.
    pub fn new() -> Self {
        Self {
            strategies: vec![
                Box::new(OperatorReplaceStrategy),
                Box::new(GuardAddStrategy),
                Box::new(TermModifyStrategy),
                Box::new(BoundAdjustStrategy),
            ],
            max_repairs: 10,
        }
    }

    /// Set max repairs.
    pub fn set_max_repairs(&mut self, max: usize) {
        self.max_repairs = max;
    }

    /// Add a custom repair strategy.
    pub fn add_strategy(&mut self, strategy: Box<dyn RepairStrategy>) {
        self.strategies.push(strategy);
    }

    /// Generate repair actions for a failed candidate.
    pub fn generate_repairs(&self, candidate: &Value, diagnostics: &[Diagnostic]) -> Vec<RepairAction> {
        let mut repairs = Vec::new();

        for strategy in &self.strategies {
            if strategy.applicable(diagnostics) {
                let strategy_repairs = strategy.generate_repairs(candidate, diagnostics);
                repairs.extend(strategy_repairs);
            }
        }

        // Sort by confidence (descending)
        repairs.sort_by(|a, b| b.confidence.partial_cmp(&a.confidence).unwrap_or(std::cmp::Ordering::Equal));

        // Limit repairs
        repairs.truncate(self.max_repairs);

        repairs
    }
}

/// Repair summary provides statistics about repair attempts.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RepairSummary {
    pub total_attempts: usize,
    pub successful_repairs: usize,
    pub by_category: HashMap<String, usize>,
    pub most_effective: Option<String>,
    pub average_confidence: f64,
}

impl RepairSummary {
    /// Create a summary from repair history.
    pub fn from_history(history: &[RepairAction]) -> Self {
        let mut by_category: HashMap<String, usize> = HashMap::new();
        let mut total_confidence = 0.0;

        for repair in history {
            let cat = format!("{:?}", repair.category).to_lowercase();
            *by_category.entry(cat).or_insert(0) += 1;
            total_confidence += repair.confidence;
        }

        let most_effective = by_category
            .iter()
            .max_by_key(|(_, count)| *count)
            .map(|(cat, _)| cat.clone());

        Self {
            total_attempts: history.len(),
            successful_repairs: 0,
            by_category,
            most_effective,
            average_confidence: if history.is_empty() {
                0.0
            } else {
                total_confidence / history.len() as f64
            },
        }
    }
}

/// Verify result from the verifier.
#[derive(Debug, Clone)]
pub struct VerifyResult {
    pub success: bool,
    pub diagnostics: Vec<Diagnostic>,
    pub duration: Duration,
}

/// CEGIS configuration.
#[derive(Debug, Clone)]
pub struct CEGISConfig {
    pub max_iterations: usize,
    pub max_candidates: usize,
    pub timeout: Duration,
    pub enable_rewrite: bool,
}

impl Default for CEGISConfig {
    fn default() -> Self {
        Self {
            max_iterations: 10,
            max_candidates: 20,
            timeout: Duration::from_secs(300),
            enable_rewrite: true,
        }
    }
}

/// CEGIS result contains the outcome of the CEGIS process.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CEGISResult {
    pub success: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub candidate: Option<Value>,
    pub iterations: usize,
    pub candidates_explored: usize,
    pub repair_history: Vec<RepairAction>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub final_diagnostics: Vec<Diagnostic>,
    pub duration_ms: u64,
}

impl CEGISResult {
    /// Create a failed result.
    pub fn failed(iterations: usize, candidates_explored: usize, duration: Duration) -> Self {
        Self {
            success: false,
            candidate: None,
            iterations,
            candidates_explored,
            repair_history: Vec::new(),
            final_diagnostics: Vec::new(),
            duration_ms: duration.as_millis() as u64,
        }
    }

    /// Create a successful result.
    pub fn succeeded(candidate: Value, iterations: usize, candidates_explored: usize, duration: Duration) -> Self {
        Self {
            success: true,
            candidate: Some(candidate),
            iterations,
            candidates_explored,
            repair_history: Vec::new(),
            final_diagnostics: Vec::new(),
            duration_ms: duration.as_millis() as u64,
        }
    }
}

/// Candidate entry for priority queue.
#[derive(Debug, Clone)]
struct CandidateEntry {
    candidate: Value,
    score: f64,
    depth: usize,
}

/// CEGIS loop performs counterexample-guided iterative refinement.
pub struct CEGISLoop<V> {
    verifier: V,
    repair_engine: RepairEngine,
    config: CEGISConfig,
}

impl<V> CEGISLoop<V>
where
    V: Fn(&Value, &Value) -> VerifyResult,
{
    /// Create a new CEGIS loop.
    pub fn new(verifier: V, repair_engine: RepairEngine, config: CEGISConfig) -> Self {
        Self {
            verifier,
            repair_engine,
            config,
        }
    }

    /// Run the CEGIS loop.
    pub fn run(&self, spec: &Value, initial_candidate: &Value) -> CEGISResult {
        let start = Instant::now();
        let mut result = CEGISResult::failed(0, 0, Duration::ZERO);

        let mut candidates = vec![CandidateEntry {
            candidate: initial_candidate.clone(),
            score: 1.0,
            depth: 0,
        }];

        let mut seen: HashSet<String> = HashSet::new();
        seen.insert(initial_candidate.to_string());

        while result.iterations < self.config.max_iterations && !candidates.is_empty() {
            // Check timeout
            if start.elapsed() > self.config.timeout {
                result.duration_ms = start.elapsed().as_millis() as u64;
                return result;
            }

            // Pop best candidate
            let current = candidates.remove(0);
            result.candidates_explored += 1;

            // Verify the candidate
            let verify_result = (self.verifier)(spec, &current.candidate);

            if verify_result.success {
                return CEGISResult::succeeded(
                    current.candidate,
                    result.iterations,
                    result.candidates_explored,
                    start.elapsed(),
                );
            }

            result.final_diagnostics = verify_result.diagnostics.clone();

            // Generate repairs based on diagnostics
            let repairs = self.repair_engine.generate_repairs(&current.candidate, &verify_result.diagnostics);

            for repair in repairs {
                let repaired = repair.apply(&current.candidate);
                let key = repaired.to_string();

                if !seen.contains(&key) && result.candidates_explored < self.config.max_candidates {
                    seen.insert(key);
                    candidates.push(CandidateEntry {
                        candidate: repaired,
                        score: repair.confidence,
                        depth: current.depth + 1,
                    });
                    result.repair_history.push(repair);
                }
            }

            // Sort candidates by score (best first)
            candidates.sort_by(|a, b| {
                b.score
                    .partial_cmp(&a.score)
                    .unwrap_or(std::cmp::Ordering::Equal)
                    .then_with(|| a.depth.cmp(&b.depth))
            });

            result.iterations += 1;
        }

        result.duration_ms = start.elapsed().as_millis() as u64;
        result
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_repair_engine_new() {
        let engine = RepairEngine::new();
        assert_eq!(engine.strategies.len(), 4);
        assert_eq!(engine.max_repairs, 10);
    }

    #[test]
    fn test_repair_action_new() {
        let action = RepairAction::new(
            "test_action",
            "Test description",
            0.8,
            RepairCategory::OperatorReplace,
        );
        assert_eq!(action.name, "test_action");
        assert_eq!(action.confidence, 0.8);
    }

    #[test]
    fn test_operator_replace_strategy() {
        let strategy = OperatorReplaceStrategy;
        let candidate = json!({"add": [{"nat": 1}, {"nat": 2}]});
        let diagnostics = vec![Diagnostic {
            category: DiagnosticCategory::TacticFailed,
            message: "tactic failed".to_string(),
            line: 0,
            column: 0,
        }];

        assert!(strategy.applicable(&diagnostics));

        let repairs = strategy.generate_repairs(&candidate, &diagnostics);
        assert!(!repairs.is_empty());
        assert!(repairs.iter().any(|r| r.name.contains("replace_add_with_sub")));
    }

    #[test]
    fn test_guard_add_strategy() {
        let strategy = GuardAddStrategy;
        let candidate = json!({"var": "s"});
        let diagnostics = vec![Diagnostic {
            category: DiagnosticCategory::GoalNotProved,
            message: "goal not proved".to_string(),
            line: 0,
            column: 0,
        }];

        assert!(strategy.applicable(&diagnostics));

        let repairs = strategy.generate_repairs(&candidate, &diagnostics);
        assert_eq!(repairs.len(), 3);
    }

    #[test]
    fn test_term_modify_strategy() {
        let strategy = TermModifyStrategy;
        let diagnostics: Vec<Diagnostic> = vec![];

        assert!(strategy.applicable(&diagnostics)); // Always applicable

        let repairs = strategy.generate_repairs(&json!({}), &diagnostics);
        assert_eq!(repairs.len(), 2);
        assert!(repairs.iter().any(|r| r.name == "wrap_pred"));
        assert!(repairs.iter().any(|r| r.name == "wrap_succ"));
    }

    #[test]
    fn test_bound_adjust_strategy() {
        let strategy = BoundAdjustStrategy;
        let candidate = json!({"le": [{"nat": 0}, {"var": "s"}]});
        let diagnostics = vec![Diagnostic {
            category: DiagnosticCategory::Other,
            message: "bound check failed".to_string(),
            line: 0,
            column: 0,
        }];

        assert!(strategy.applicable(&diagnostics));

        let repairs = strategy.generate_repairs(&candidate, &diagnostics);
        assert!(!repairs.is_empty());
    }

    #[test]
    fn test_generate_repairs_sorted_by_confidence() {
        let engine = RepairEngine::new();
        let candidate = json!({"add": [{"nat": 1}, {"nat": 2}]});
        let diagnostics = vec![Diagnostic {
            category: DiagnosticCategory::GoalNotProved,
            message: "test".to_string(),
            line: 0,
            column: 0,
        }];

        let repairs = engine.generate_repairs(&candidate, &diagnostics);

        // Check repairs are sorted by confidence descending
        for i in 1..repairs.len() {
            assert!(repairs[i - 1].confidence >= repairs[i].confidence);
        }
    }

    #[test]
    fn test_repair_summary() {
        let history = vec![
            RepairAction::new("a", "desc", 0.5, RepairCategory::OperatorReplace),
            RepairAction::new("b", "desc", 0.7, RepairCategory::OperatorReplace),
            RepairAction::new("c", "desc", 0.3, RepairCategory::GuardAdd),
        ];

        let summary = RepairSummary::from_history(&history);
        assert_eq!(summary.total_attempts, 3);
        assert!((summary.average_confidence - 0.5).abs() < 0.01);
    }

    #[test]
    fn test_cegis_config_default() {
        let config = CEGISConfig::default();
        assert_eq!(config.max_iterations, 10);
        assert_eq!(config.max_candidates, 20);
        assert!(config.enable_rewrite);
    }

    #[test]
    fn test_cegis_result_failed() {
        let result = CEGISResult::failed(5, 10, Duration::from_millis(100));
        assert!(!result.success);
        assert!(result.candidate.is_none());
        assert_eq!(result.iterations, 5);
        assert_eq!(result.candidates_explored, 10);
    }

    #[test]
    fn test_cegis_result_succeeded() {
        let candidate = json!({"result": true});
        let result = CEGISResult::succeeded(candidate.clone(), 3, 5, Duration::from_millis(50));
        assert!(result.success);
        assert_eq!(result.candidate, Some(candidate));
        assert_eq!(result.iterations, 3);
    }

    #[test]
    fn test_cegis_loop_success() {
        // Simple verifier that succeeds on specific candidate
        let verifier = |_spec: &Value, candidate: &Value| -> VerifyResult {
            if candidate.get("success").and_then(|v| v.as_bool()).unwrap_or(false) {
                VerifyResult {
                    success: true,
                    diagnostics: vec![],
                    duration: Duration::from_millis(10),
                }
            } else {
                VerifyResult {
                    success: false,
                    diagnostics: vec![Diagnostic {
                        category: DiagnosticCategory::GoalNotProved,
                        message: "not proved".to_string(),
                        line: 0,
                        column: 0,
                    }],
                    duration: Duration::from_millis(10),
                }
            }
        };

        let repair_engine = RepairEngine::new();
        let config = CEGISConfig::default();
        let cegis = CEGISLoop::new(verifier, repair_engine, config);

        // Start with success candidate
        let spec = json!({});
        let initial = json!({"success": true});
        let result = cegis.run(&spec, &initial);

        assert!(result.success);
    }

    #[test]
    fn test_cegis_loop_max_iterations() {
        // Verifier that always fails
        let verifier = |_spec: &Value, _candidate: &Value| -> VerifyResult {
            VerifyResult {
                success: false,
                diagnostics: vec![Diagnostic {
                    category: DiagnosticCategory::GoalNotProved,
                    message: "never succeeds".to_string(),
                    line: 0,
                    column: 0,
                }],
                duration: Duration::from_millis(10),
            }
        };

        let repair_engine = RepairEngine::new();
        let mut config = CEGISConfig::default();
        config.max_iterations = 3;
        config.max_candidates = 5;

        let cegis = CEGISLoop::new(verifier, repair_engine, config);

        let spec = json!({});
        let initial = json!({"add": [{"nat": 1}, {"nat": 2}]});
        let result = cegis.run(&spec, &initial);

        assert!(!result.success);
        assert!(result.iterations <= 3);
    }

    #[test]
    fn test_no_repairs_for_empty_diagnostics() {
        let engine = RepairEngine::new();
        let candidate = json!({});
        let diagnostics: Vec<Diagnostic> = vec![];

        let repairs = engine.generate_repairs(&candidate, &diagnostics);

        // term_modify is always applicable
        assert!(repairs.iter().all(|r| r.category == RepairCategory::TermReplace));
    }

    #[test]
    fn test_repair_categories_serialization() {
        let action = RepairAction::new("test", "test", 0.5, RepairCategory::OperatorReplace);
        let json = serde_json::to_string(&action).unwrap();
        assert!(json.contains("operator_replace"));
    }
}
