// Package improvement provides the self-improvement loop with safety guarantees.
package improvement

import (
	"math"

	"github.com/neurosymbolic/validator/internal/metrics"
)

// UtilityFunction computes a scalar utility value for multi-objective optimization.
type UtilityFunction struct {
	// Weights for each objective.
	Weights ObjectiveWeights

	// Strategy determines how objectives are combined.
	Strategy CombinationStrategy

	// Constraints that must be satisfied.
	Constraints []Constraint
}

// ObjectiveWeights defines weights for different objectives.
type ObjectiveWeights struct {
	ProofSuccess  float64 `json:"proof_success"`  // Weight for proof success (0-1)
	Speed         float64 `json:"speed"`          // Weight for faster proofs
	Simplicity    float64 `json:"simplicity"`     // Weight for simpler expressions
	Reusability   float64 `json:"reusability"`    // Weight for proof reuse
	Stability     float64 `json:"stability"`      // Weight for consistent results
}

// CombinationStrategy determines how objectives are combined.
type CombinationStrategy string

const (
	// StrategyWeightedSum uses weighted sum of normalized objectives.
	StrategyWeightedSum CombinationStrategy = "weighted_sum"
	// StrategyWeightedProduct uses weighted product (geometric mean).
	StrategyWeightedProduct CombinationStrategy = "weighted_product"
	// StrategyLexicographic optimizes objectives in priority order.
	StrategyLexicographic CombinationStrategy = "lexicographic"
	// StrategySatisficing accepts any solution meeting thresholds.
	StrategySatisficing CombinationStrategy = "satisficing"
	// StrategyPareto uses Pareto dominance with tiebreaking.
	StrategyPareto CombinationStrategy = "pareto"
)

// Constraint defines a hard constraint that must be satisfied.
type Constraint struct {
	Name      string  `json:"name"`
	Metric    string  `json:"metric"`
	Operator  string  `json:"operator"` // ">=", "<=", "==", "!="
	Threshold float64 `json:"threshold"`
}

// NewUtilityFunction creates a utility function with default weights.
func NewUtilityFunction() *UtilityFunction {
	return &UtilityFunction{
		Weights: ObjectiveWeights{
			ProofSuccess: 1.0,
			Speed:        0.3,
			Simplicity:   0.2,
			Reusability:  0.2,
			Stability:    0.1,
		},
		Strategy:    StrategyPareto,
		Constraints: defaultConstraints(),
	}
}

// NewUtilityFunctionWithWeights creates a utility function with custom weights.
func NewUtilityFunctionWithWeights(weights ObjectiveWeights, strategy CombinationStrategy) *UtilityFunction {
	return &UtilityFunction{
		Weights:     weights,
		Strategy:    strategy,
		Constraints: defaultConstraints(),
	}
}

// defaultConstraints returns the default hard constraints.
func defaultConstraints() []Constraint {
	return []Constraint{
		{Name: "must_succeed", Metric: "proof_success", Operator: "==", Threshold: 1.0},
	}
}

// Compute calculates the utility value for a metric report.
func (u *UtilityFunction) Compute(report *metrics.MetricReport) float64 {
	if report == nil {
		return 0.0
	}

	// Check hard constraints first
	if !u.satisfiesConstraints(report) {
		return 0.0
	}

	switch u.Strategy {
	case StrategyWeightedSum:
		return u.weightedSum(report)
	case StrategyWeightedProduct:
		return u.weightedProduct(report)
	case StrategyLexicographic:
		return u.lexicographic(report)
	case StrategySatisficing:
		return u.satisficing(report)
	case StrategyPareto:
		return u.paretoScore(report)
	default:
		return u.weightedSum(report)
	}
}

// satisfiesConstraints checks if all hard constraints are met.
func (u *UtilityFunction) satisfiesConstraints(report *metrics.MetricReport) bool {
	for _, c := range u.Constraints {
		val := u.getMetricValue(report, c.Metric)
		if !c.evaluate(val) {
			return false
		}
	}
	return true
}

// evaluate checks if a constraint is satisfied.
func (c *Constraint) evaluate(val float64) bool {
	switch c.Operator {
	case ">=":
		return val >= c.Threshold
	case "<=":
		return val <= c.Threshold
	case "==":
		return math.Abs(val-c.Threshold) < 1e-9
	case "!=":
		return math.Abs(val-c.Threshold) >= 1e-9
	case ">":
		return val > c.Threshold
	case "<":
		return val < c.Threshold
	default:
		return true
	}
}

// weightedSum computes utility as weighted sum of normalized objectives.
func (u *UtilityFunction) weightedSum(report *metrics.MetricReport) float64 {
	objectives := u.normalizeObjectives(report)

	sum := 0.0
	sum += u.Weights.ProofSuccess * objectives.ProofSuccess
	sum += u.Weights.Speed * objectives.Speed
	sum += u.Weights.Simplicity * objectives.Simplicity
	sum += u.Weights.Reusability * objectives.Reusability
	sum += u.Weights.Stability * objectives.Stability

	totalWeight := u.Weights.ProofSuccess + u.Weights.Speed + u.Weights.Simplicity +
		u.Weights.Reusability + u.Weights.Stability

	if totalWeight > 0 {
		return sum / totalWeight
	}
	return sum
}

// weightedProduct computes utility as weighted geometric mean.
func (u *UtilityFunction) weightedProduct(report *metrics.MetricReport) float64 {
	objectives := u.normalizeObjectives(report)

	// Avoid log(0)
	eps := 1e-10
	logSum := 0.0
	totalWeight := 0.0

	if u.Weights.ProofSuccess > 0 {
		logSum += u.Weights.ProofSuccess * math.Log(objectives.ProofSuccess+eps)
		totalWeight += u.Weights.ProofSuccess
	}
	if u.Weights.Speed > 0 {
		logSum += u.Weights.Speed * math.Log(objectives.Speed+eps)
		totalWeight += u.Weights.Speed
	}
	if u.Weights.Simplicity > 0 {
		logSum += u.Weights.Simplicity * math.Log(objectives.Simplicity+eps)
		totalWeight += u.Weights.Simplicity
	}
	if u.Weights.Reusability > 0 {
		logSum += u.Weights.Reusability * math.Log(objectives.Reusability+eps)
		totalWeight += u.Weights.Reusability
	}
	if u.Weights.Stability > 0 {
		logSum += u.Weights.Stability * math.Log(objectives.Stability+eps)
		totalWeight += u.Weights.Stability
	}

	if totalWeight > 0 {
		return math.Exp(logSum / totalWeight)
	}
	return 0.0
}

// lexicographic orders objectives by priority and returns first differentiating score.
func (u *UtilityFunction) lexicographic(report *metrics.MetricReport) float64 {
	objectives := u.normalizeObjectives(report)

	// Priority order: ProofSuccess > Speed > Simplicity > Reusability > Stability
	// Encode as a single number where higher priority objectives have larger magnitude
	score := 0.0
	score += objectives.ProofSuccess * 1e8
	score += objectives.Speed * 1e6
	score += objectives.Simplicity * 1e4
	score += objectives.Reusability * 1e2
	score += objectives.Stability * 1e0

	return score
}

// satisficing returns 1 if all objectives meet thresholds, 0 otherwise.
func (u *UtilityFunction) satisficing(report *metrics.MetricReport) float64 {
	objectives := u.normalizeObjectives(report)

	// Default thresholds (can be made configurable)
	if objectives.ProofSuccess < 1.0 {
		return 0.0
	}
	if objectives.Speed < 0.1 { // Very slow
		return 0.0
	}

	return 1.0
}

// paretoScore computes a score suitable for Pareto comparison.
func (u *UtilityFunction) paretoScore(report *metrics.MetricReport) float64 {
	// Use weighted sum as tiebreaker for Pareto-incomparable solutions
	return u.weightedSum(report)
}

// NormalizedObjectives holds objectives normalized to [0, 1] where higher is better.
type NormalizedObjectives struct {
	ProofSuccess float64
	Speed        float64
	Simplicity   float64
	Reusability  float64
	Stability    float64
}

// normalizeObjectives converts raw metrics to normalized objectives.
func (u *UtilityFunction) normalizeObjectives(report *metrics.MetricReport) NormalizedObjectives {
	obj := NormalizedObjectives{}

	// ProofSuccess: binary
	if report.ProofSuccess {
		obj.ProofSuccess = 1.0
	}

	// Speed: inverse of duration, normalized to [0, 1]
	// Assume 60s is the worst acceptable, 0s is best
	maxDuration := 60000.0 // 60 seconds in ms
	obj.Speed = math.Max(0, 1.0-float64(report.DurationMs)/maxDuration)

	// Simplicity: inverse of complexity
	// Assume complexity 100 is worst
	maxComplexity := 100.0
	obj.Simplicity = math.Max(0, 1.0-float64(report.Complexity)/maxComplexity)

	// Reusability: direct use of reuse ratio
	obj.Reusability = report.ReuseRatio

	// Stability: inverse of error count (fewer errors = more stable)
	// No errors = 1.0, 10+ errors = 0.0
	maxErrors := 10.0
	obj.Stability = math.Max(0, 1.0-float64(report.ErrorCount)/maxErrors)

	return obj
}

// getMetricValue extracts a metric value by name.
func (u *UtilityFunction) getMetricValue(report *metrics.MetricReport, name string) float64 {
	switch name {
	case "proof_success":
		if report.ProofSuccess {
			return 1.0
		}
		return 0.0
	case "duration_ms":
		return float64(report.DurationMs)
	case "complexity":
		return float64(report.Complexity)
	case "reuse_ratio":
		return report.ReuseRatio
	case "error_count":
		return float64(report.ErrorCount)
	case "proof_steps":
		return float64(report.ProofSteps)
	default:
		if v, ok := report.AdditionalMetrics[name]; ok {
			return v
		}
		return 0.0
	}
}

// Compare compares two reports using this utility function.
// Returns positive if a is better, negative if b is better, 0 if equal.
func (u *UtilityFunction) Compare(a, b *metrics.MetricReport) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	utilA := u.Compute(a)
	utilB := u.Compute(b)

	if utilA > utilB {
		return 1
	}
	if utilB > utilA {
		return -1
	}
	return 0
}

// IsBetter returns true if a is strictly better than b.
func (u *UtilityFunction) IsBetter(a, b *metrics.MetricReport) bool {
	return u.Compare(a, b) > 0
}

// SelectBest selects the best report from a slice.
func (u *UtilityFunction) SelectBest(reports []*metrics.MetricReport) *metrics.MetricReport {
	if len(reports) == 0 {
		return nil
	}

	best := reports[0]
	for _, r := range reports[1:] {
		if u.IsBetter(r, best) {
			best = r
		}
	}
	return best
}

// RankReports ranks reports by utility (best first).
func (u *UtilityFunction) RankReports(reports []*metrics.MetricReport) []*metrics.MetricReport {
	if len(reports) == 0 {
		return nil
	}

	// Create a copy to avoid modifying the original
	ranked := make([]*metrics.MetricReport, len(reports))
	copy(ranked, reports)

	// Sort by utility descending
	for i := 0; i < len(ranked)-1; i++ {
		for j := 0; j < len(ranked)-i-1; j++ {
			if u.IsBetter(ranked[j+1], ranked[j]) {
				ranked[j], ranked[j+1] = ranked[j+1], ranked[j]
			}
		}
	}

	return ranked
}

// AddConstraint adds a hard constraint.
func (u *UtilityFunction) AddConstraint(c Constraint) {
	u.Constraints = append(u.Constraints, c)
}

// RemoveConstraint removes a constraint by name.
func (u *UtilityFunction) RemoveConstraint(name string) {
	for i, c := range u.Constraints {
		if c.Name == name {
			u.Constraints = append(u.Constraints[:i], u.Constraints[i+1:]...)
			return
		}
	}
}
