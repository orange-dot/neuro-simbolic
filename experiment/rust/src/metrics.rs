//! Metrics module for quantitative evaluation of proof improvements.
//!
//! Provides Pareto dominance comparison and weighted scoring for proof attempts.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// MetricReport captures quantitative measurements for a proof attempt.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct MetricReport {
    /// Indicates if the proof completed successfully.
    pub proof_success: bool,

    /// Proof checking duration in milliseconds.
    pub duration_ms: i64,

    /// Number of proof steps. -1 if not available.
    pub proof_steps: i32,

    /// Measure of IR/proof complexity.
    pub complexity: i32,

    /// Fraction of proof steps reused from cache [0.0, 1.0].
    pub reuse_ratio: f64,

    /// Number of errors in the proof attempt.
    pub error_count: i32,

    /// Number of warnings in the proof attempt.
    pub warning_count: i32,

    /// SHA256 hash of the IR document.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub ir_hash: Option<String>,

    /// Domain-specific metrics.
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub additional_metrics: HashMap<String, f64>,
}

impl Default for MetricReport {
    fn default() -> Self {
        Self::new()
    }
}

impl MetricReport {
    /// Creates a new MetricReport with defaults.
    pub fn new() -> Self {
        MetricReport {
            proof_success: false,
            duration_ms: 0,
            proof_steps: -1,
            complexity: 0,
            reuse_ratio: 0.0,
            error_count: 0,
            warning_count: 0,
            ir_hash: None,
            additional_metrics: HashMap::new(),
        }
    }
}

/// MetricWeight defines the weight for a metric in multi-objective optimization.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct MetricWeight {
    pub name: String,
    pub weight: f64,
    /// If true, higher values are better.
    pub higher: bool,
}

/// Returns the default metric weights for evaluation.
pub fn default_weights() -> Vec<MetricWeight> {
    vec![
        MetricWeight { name: "proof_success".to_string(), weight: 1.0, higher: true },
        MetricWeight { name: "duration_ms".to_string(), weight: 0.3, higher: false },
        MetricWeight { name: "proof_steps".to_string(), weight: 0.2, higher: false },
        MetricWeight { name: "complexity".to_string(), weight: 0.1, higher: false },
        MetricWeight { name: "reuse_ratio".to_string(), weight: 0.2, higher: true },
        MetricWeight { name: "error_count".to_string(), weight: 0.5, higher: false },
    ]
}

/// Result of comparing two MetricReports.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum ComparisonResult {
    /// First report is strictly better.
    BetterThan = 1,
    /// First report is strictly worse.
    WorseThan = -1,
    /// Neither dominates the other (Pareto-incomparable).
    Incomparable = 0,
    /// Reports are equal on all metrics.
    Equal = 2,
}

impl std::fmt::Display for ComparisonResult {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            ComparisonResult::BetterThan => write!(f, "better"),
            ComparisonResult::WorseThan => write!(f, "worse"),
            ComparisonResult::Incomparable => write!(f, "incomparable"),
            ComparisonResult::Equal => write!(f, "equal"),
        }
    }
}

/// AcceptDecision represents whether a candidate should be accepted.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct AcceptDecision {
    pub accept: bool,
    pub reason: String,
    pub comparison: ComparisonResult,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub normalized_scores: HashMap<String, f64>,
}

/// Evaluator compares MetricReports using Pareto dominance.
pub struct Evaluator {
    pub weights: Vec<MetricWeight>,
}

impl Default for Evaluator {
    fn default() -> Self {
        Self::new()
    }
}

impl Evaluator {
    /// Creates an evaluator with default weights.
    pub fn new() -> Self {
        Evaluator {
            weights: default_weights(),
        }
    }

    /// Creates an evaluator with custom weights.
    pub fn with_weights(weights: Vec<MetricWeight>) -> Self {
        Evaluator { weights }
    }

    /// Performs Pareto dominance comparison between two reports.
    pub fn compare(&self, a: Option<&MetricReport>, b: Option<&MetricReport>) -> ComparisonResult {
        match (a, b) {
            (None, None) => ComparisonResult::Equal,
            (None, Some(_)) => ComparisonResult::WorseThan,
            (Some(_), None) => ComparisonResult::BetterThan,
            (Some(a), Some(b)) => self.compare_reports(a, b),
        }
    }

    fn compare_reports(&self, a: &MetricReport, b: &MetricReport) -> ComparisonResult {
        let mut a_better = 0;
        let mut b_better = 0;

        for w in &self.weights {
            let mut a_val = self.get_metric_value(a, &w.name);
            let mut b_val = self.get_metric_value(b, &w.name);

            // Normalize direction: higher is always better after this
            if !w.higher {
                a_val = -a_val;
                b_val = -b_val;
            }

            if a_val > b_val {
                a_better += 1;
            } else if b_val > a_val {
                b_better += 1;
            }
        }

        if a_better > 0 && b_better == 0 {
            ComparisonResult::BetterThan
        } else if b_better > 0 && a_better == 0 {
            ComparisonResult::WorseThan
        } else if a_better == 0 && b_better == 0 {
            ComparisonResult::Equal
        } else {
            ComparisonResult::Incomparable
        }
    }

    fn get_metric_value(&self, m: &MetricReport, name: &str) -> f64 {
        match name {
            "proof_success" => if m.proof_success { 1.0 } else { 0.0 },
            "duration_ms" => m.duration_ms as f64,
            "proof_steps" => {
                if m.proof_steps < 0 {
                    f64::MAX
                } else {
                    m.proof_steps as f64
                }
            }
            "complexity" => m.complexity as f64,
            "reuse_ratio" => m.reuse_ratio,
            "error_count" => m.error_count as f64,
            "warning_count" => m.warning_count as f64,
            _ => m.additional_metrics.get(name).copied().unwrap_or(0.0),
        }
    }

    /// Calculates a single weighted score (higher is better).
    pub fn weighted_score(&self, m: Option<&MetricReport>) -> f64 {
        let m = match m {
            Some(m) => m,
            None => return 0.0,
        };

        let mut score = 0.0;
        for w in &self.weights {
            let val = self.get_metric_value(m, &w.name);
            let normalized = self.normalize_metric(&w.name, val, w.higher);
            score += w.weight * normalized;
        }
        score
    }

    fn normalize_metric(&self, name: &str, val: f64, _higher: bool) -> f64 {
        match name {
            "proof_success" => val,
            "duration_ms" => (1.0 - val / 60000.0).max(0.0),
            "proof_steps" => {
                if val == f64::MAX || val < 0.0 {
                    0.0
                } else {
                    (1.0 - val / 10000.0).max(0.0)
                }
            }
            "complexity" => (1.0 - val / 100.0).max(0.0),
            "reuse_ratio" => val,
            "error_count" | "warning_count" => (1.0 - val / 10.0).max(0.0),
            _ => val.clamp(0.0, 1.0),
        }
    }

    /// Returns all metrics normalized to [0, 1] (higher is better).
    pub fn normalized_scores(&self, m: &MetricReport) -> HashMap<String, f64> {
        let mut scores = HashMap::new();
        for w in &self.weights {
            let val = self.get_metric_value(m, &w.name);
            scores.insert(w.name.clone(), self.normalize_metric(&w.name, val, w.higher));
        }
        scores
    }

    /// Decides whether a new candidate should be accepted.
    pub fn should_accept(
        &self,
        new_report: &MetricReport,
        baseline_report: Option<&MetricReport>,
    ) -> AcceptDecision {
        let normalized_scores = self.normalized_scores(new_report);

        // If no baseline, accept if proof succeeded
        if baseline_report.is_none() {
            return AcceptDecision {
                accept: new_report.proof_success,
                reason: if new_report.proof_success {
                    "no baseline, proof succeeded".to_string()
                } else {
                    "no baseline, proof failed".to_string()
                },
                comparison: ComparisonResult::BetterThan,
                normalized_scores,
            };
        }

        let baseline = baseline_report.unwrap();
        let comparison = self.compare(Some(new_report), Some(baseline));

        let (accept, reason) = match comparison {
            ComparisonResult::BetterThan => (true, "Pareto-dominates baseline".to_string()),
            ComparisonResult::WorseThan => (false, "dominated by baseline".to_string()),
            ComparisonResult::Equal => (false, "equal to baseline, no improvement".to_string()),
            ComparisonResult::Incomparable => {
                let new_score = self.weighted_score(Some(new_report));
                let base_score = self.weighted_score(Some(baseline));

                if new_score > base_score {
                    (
                        true,
                        format!(
                            "Pareto-incomparable, better weighted score ({:.3} > {:.3})",
                            new_score, base_score
                        ),
                    )
                } else {
                    (
                        false,
                        format!(
                            "Pareto-incomparable, lower weighted score ({:.3} <= {:.3})",
                            new_score, base_score
                        ),
                    )
                }
            }
        };

        AcceptDecision {
            accept,
            reason,
            comparison,
            normalized_scores,
        }
    }

    /// Checks if a report is Pareto-optimal in a set of reports.
    pub fn is_pareto_optimal(&self, report: &MetricReport, others: &[&MetricReport]) -> bool {
        for other in others {
            if self.compare(Some(other), Some(report)) == ComparisonResult::BetterThan {
                return false;
            }
        }
        true
    }

    /// Returns the Pareto-optimal subset of reports.
    pub fn pareto_frontier<'a>(&self, reports: &[&'a MetricReport]) -> Vec<&'a MetricReport> {
        if reports.is_empty() {
            return vec![];
        }

        reports
            .iter()
            .filter(|r| self.is_pareto_optimal(r, reports))
            .copied()
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_default_metric_report() {
        let report = MetricReport::new();
        assert!(!report.proof_success);
        assert_eq!(report.duration_ms, 0);
        assert_eq!(report.proof_steps, -1);
        assert_eq!(report.complexity, 0);
        assert_eq!(report.reuse_ratio, 0.0);
        assert_eq!(report.error_count, 0);
        assert!(report.additional_metrics.is_empty());
    }

    #[test]
    fn test_default_weights() {
        let weights = default_weights();
        assert_eq!(weights.len(), 6);
        assert_eq!(weights[0].name, "proof_success");
        assert_eq!(weights[0].weight, 1.0);
        assert!(weights[0].higher);
    }

    #[test]
    fn test_compare_a_dominates() {
        let eval = Evaluator::new();
        let a = MetricReport {
            proof_success: true,
            duration_ms: 100,
            proof_steps: 10,
            complexity: 5,
            reuse_ratio: 0.8,
            error_count: 0,
            ..Default::default()
        };
        let b = MetricReport {
            proof_success: false,
            duration_ms: 200,
            proof_steps: 20,
            complexity: 10,
            reuse_ratio: 0.5,
            error_count: 2,
            ..Default::default()
        };
        assert_eq!(eval.compare(Some(&a), Some(&b)), ComparisonResult::BetterThan);
    }

    #[test]
    fn test_compare_equal() {
        let eval = Evaluator::new();
        let a = MetricReport {
            proof_success: true,
            duration_ms: 100,
            proof_steps: 10,
            complexity: 5,
            reuse_ratio: 0.5,
            error_count: 0,
            ..Default::default()
        };
        let b = a.clone();
        assert_eq!(eval.compare(Some(&a), Some(&b)), ComparisonResult::Equal);
    }

    #[test]
    fn test_compare_null() {
        let eval = Evaluator::new();
        let a = MetricReport::new();

        assert_eq!(eval.compare(None, None), ComparisonResult::Equal);
        assert_eq!(eval.compare(None, Some(&a)), ComparisonResult::WorseThan);
        assert_eq!(eval.compare(Some(&a), None), ComparisonResult::BetterThan);
    }

    #[test]
    fn test_should_accept_no_baseline() {
        let eval = Evaluator::new();
        let mut report = MetricReport::new();
        report.proof_success = true;

        let decision = eval.should_accept(&report, None);
        assert!(decision.accept);
        assert!(decision.reason.contains("no baseline"));
    }
}
