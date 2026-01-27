// Package metrics provides quantitative evaluation of proof improvements.
package metrics

import (
	"fmt"
	"math"
)

// Evaluator compares MetricReports using Pareto dominance.
type Evaluator struct {
	Weights []MetricWeight
}

// NewEvaluator creates an evaluator with default weights.
func NewEvaluator() *Evaluator {
	return &Evaluator{
		Weights: DefaultWeights(),
	}
}

// NewEvaluatorWithWeights creates an evaluator with custom weights.
func NewEvaluatorWithWeights(weights []MetricWeight) *Evaluator {
	return &Evaluator{
		Weights: weights,
	}
}

// Compare performs Pareto dominance comparison between two reports.
// Returns BetterThan if a dominates b, WorseThan if b dominates a,
// Incomparable if neither dominates, or Equal if all metrics are equal.
func (e *Evaluator) Compare(a, b *MetricReport) ComparisonResult {
	if a == nil || b == nil {
		if a == nil && b == nil {
			return Equal
		}
		if a == nil {
			return WorseThan
		}
		return BetterThan
	}

	aBetter := 0 // count of metrics where a is strictly better
	bBetter := 0 // count of metrics where b is strictly better

	for _, w := range e.Weights {
		aVal := e.getMetricValue(a, w.Name)
		bVal := e.getMetricValue(b, w.Name)

		// Normalize direction: higher is always better after this
		if !w.Higher {
			aVal = -aVal
			bVal = -bVal
		}

		if aVal > bVal {
			aBetter++
		} else if bVal > aVal {
			bBetter++
		}
	}

	if aBetter > 0 && bBetter == 0 {
		return BetterThan
	}
	if bBetter > 0 && aBetter == 0 {
		return WorseThan
	}
	if aBetter == 0 && bBetter == 0 {
		return Equal
	}
	return Incomparable
}

// getMetricValue extracts a metric value by name.
func (e *Evaluator) getMetricValue(m *MetricReport, name string) float64 {
	switch name {
	case "proof_success":
		if m.ProofSuccess {
			return 1.0
		}
		return 0.0
	case "duration_ms":
		return float64(m.DurationMs)
	case "proof_steps":
		if m.ProofSteps < 0 {
			return math.MaxFloat64 // unknown = worst case
		}
		return float64(m.ProofSteps)
	case "complexity":
		return float64(m.Complexity)
	case "reuse_ratio":
		return m.ReuseRatio
	case "error_count":
		return float64(m.ErrorCount)
	case "warning_count":
		return float64(m.WarningCount)
	default:
		if v, ok := m.AdditionalMetrics[name]; ok {
			return v
		}
		return 0.0
	}
}

// WeightedScore calculates a single weighted score (for ranking).
// Higher scores are always better.
func (e *Evaluator) WeightedScore(m *MetricReport) float64 {
	if m == nil {
		return 0.0
	}

	score := 0.0
	for _, w := range e.Weights {
		val := e.getMetricValue(m, w.Name)

		// Normalize to [0, 1] range based on reasonable bounds
		normalized := e.normalizeMetric(w.Name, val, w.Higher)
		score += w.Weight * normalized
	}

	return score
}

// normalizeMetric normalizes a metric value to [0, 1] where 1 is best.
func (e *Evaluator) normalizeMetric(name string, val float64, higher bool) float64 {
	var normalized float64

	switch name {
	case "proof_success":
		normalized = val // already 0 or 1
	case "duration_ms":
		// Assume 0-60000ms range, with 0 being best
		normalized = math.Max(0, 1.0-val/60000.0)
	case "proof_steps":
		if val == math.MaxFloat64 || val < 0 {
			normalized = 0.0
		} else {
			// Assume 0-10000 steps range
			normalized = math.Max(0, 1.0-val/10000.0)
		}
	case "complexity":
		// Assume 0-100 complexity range
		normalized = math.Max(0, 1.0-val/100.0)
	case "reuse_ratio":
		normalized = val // already 0-1
	case "error_count", "warning_count":
		// 0 errors is best, more than 10 is worst
		normalized = math.Max(0, 1.0-val/10.0)
	default:
		// For unknown metrics, assume [0, 1] range
		normalized = math.Min(1.0, math.Max(0, val))
	}

	// If higher is worse, invert
	if !higher {
		// Already handled in normalization logic above
	}

	return normalized
}

// NormalizedScores returns all metrics normalized to [0, 1] (higher is better).
func (e *Evaluator) NormalizedScores(m *MetricReport) map[string]float64 {
	scores := make(map[string]float64)
	for _, w := range e.Weights {
		val := e.getMetricValue(m, w.Name)
		scores[w.Name] = e.normalizeMetric(w.Name, val, w.Higher)
	}
	return scores
}

// ShouldAccept decides whether a new candidate should be accepted.
// It uses Pareto dominance with a fallback to weighted scoring.
func (e *Evaluator) ShouldAccept(newReport, baselineReport *MetricReport) AcceptDecision {
	decision := AcceptDecision{
		NormalizedScores: e.NormalizedScores(newReport),
	}

	// If no baseline, accept if proof succeeded
	if baselineReport == nil {
		decision.Accept = newReport.ProofSuccess
		if decision.Accept {
			decision.Reason = "no baseline, proof succeeded"
		} else {
			decision.Reason = "no baseline, proof failed"
		}
		decision.Compare = BetterThan
		return decision
	}

	// Compare using Pareto dominance
	decision.Compare = e.Compare(newReport, baselineReport)

	switch decision.Compare {
	case BetterThan:
		decision.Accept = true
		decision.Reason = "Pareto-dominates baseline"
	case WorseThan:
		decision.Accept = false
		decision.Reason = "dominated by baseline"
	case Equal:
		decision.Accept = false
		decision.Reason = "equal to baseline, no improvement"
	case Incomparable:
		// Use weighted score as tiebreaker
		newScore := e.WeightedScore(newReport)
		baseScore := e.WeightedScore(baselineReport)

		if newScore > baseScore {
			decision.Accept = true
			decision.Reason = fmt.Sprintf("Pareto-incomparable, better weighted score (%.3f > %.3f)", newScore, baseScore)
		} else {
			decision.Accept = false
			decision.Reason = fmt.Sprintf("Pareto-incomparable, lower weighted score (%.3f <= %.3f)", newScore, baseScore)
		}
	}

	return decision
}

// IsParetoOptimal checks if a report is Pareto-optimal in a set of reports.
func (e *Evaluator) IsParetoOptimal(report *MetricReport, others []*MetricReport) bool {
	for _, other := range others {
		if e.Compare(other, report) == BetterThan {
			return false // dominated by another report
		}
	}
	return true
}

// ParetoFrontier returns the Pareto-optimal subset of reports.
func (e *Evaluator) ParetoFrontier(reports []*MetricReport) []*MetricReport {
	if len(reports) == 0 {
		return nil
	}

	var frontier []*MetricReport
	for _, r := range reports {
		if e.IsParetoOptimal(r, reports) {
			frontier = append(frontier, r)
		}
	}
	return frontier
}
