package improvement

import (
	"testing"

	"github.com/neurosymbolic/validator/internal/metrics"
)

func TestUtilityFunction(t *testing.T) {
	uf := NewUtilityFunction()

	// Test successful proof
	good := &metrics.MetricReport{
		ProofSuccess: true,
		DurationMs:   100,
		Complexity:   10,
		ReuseRatio:   0.5,
		ErrorCount:   0,
	}

	// Test failed proof
	bad := &metrics.MetricReport{
		ProofSuccess: false,
		DurationMs:   5000,
		Complexity:   50,
		ReuseRatio:   0.0,
		ErrorCount:   5,
	}

	goodUtil := uf.Compute(good)
	badUtil := uf.Compute(bad)

	if goodUtil <= 0 {
		t.Error("good report should have positive utility")
	}

	if badUtil != 0 {
		t.Error("failed proof should have zero utility due to constraint")
	}

	if !uf.IsBetter(good, bad) {
		t.Error("good should be better than bad")
	}
}

func TestUtilityRanking(t *testing.T) {
	uf := NewUtilityFunction()

	reports := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 500, Complexity: 30},
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
		{ProofSuccess: true, DurationMs: 300, Complexity: 20},
		{ProofSuccess: false, DurationMs: 50, Complexity: 5}, // Should be last
	}

	ranked := uf.RankReports(reports)

	// First should be the fastest successful
	if !ranked[0].ProofSuccess || ranked[0].DurationMs != 100 {
		t.Errorf("expected fastest successful first, got duration=%d", ranked[0].DurationMs)
	}

	// Last should be the failed one
	if ranked[len(ranked)-1].ProofSuccess {
		t.Error("failed proof should be ranked last")
	}
}

func TestSafetyChecker(t *testing.T) {
	sc := NewSafetyChecker()

	// Test no regression
	before := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
	}
	after := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, DurationMs: 90},
	}

	result := sc.Check(before, after)
	if !result.Safe {
		t.Errorf("improvement should be safe, got violations: %v", result.Violations)
	}

	// Test regression detection
	afterRegression := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: false, DurationMs: 200},
	}

	result = sc.Check(before, afterRegression)
	if result.Safe {
		t.Error("regression should be detected as unsafe")
	}
}

func TestSafetyHistory(t *testing.T) {
	sc := NewSafetyChecker()

	state1 := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
	}
	state2 := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, DurationMs: 90},
	}

	sc.RecordState(state1, "initial")
	sc.RecordState(state2, "improved")

	last := sc.GetLastSafeState()
	if last != state2 {
		t.Error("expected last state to be state2")
	}

	rollback := sc.Rollback()
	if rollback != state1 {
		t.Error("rollback should return state1")
	}
}

func TestCustomInvariant(t *testing.T) {
	sc := NewSafetyChecker()

	// Add custom invariant: complexity must decrease
	custom := NewCustomInvariant("complexity_decrease", SeverityWarning, func(before, after *SafetyState) error {
		if before == nil || before.Metrics == nil || after == nil || after.Metrics == nil {
			return nil
		}
		if after.Metrics.Complexity > before.Metrics.Complexity {
			return errComplexityIncreased
		}
		return nil
	})
	sc.AddInvariant(custom)

	before := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, Complexity: 10},
	}
	afterWorse := &SafetyState{
		Metrics: &metrics.MetricReport{ProofSuccess: true, Complexity: 20},
	}

	result := sc.Check(before, afterWorse)
	if result.Safe {
		t.Error("complexity increase should violate custom invariant in strict mode")
	}
}

var errComplexityIncreased = &complexityError{}

type complexityError struct{}

func (e *complexityError) Error() string { return "complexity increased" }

func TestConstraints(t *testing.T) {
	uf := NewUtilityFunction()

	// Add constraint: duration must be under 1 second
	uf.AddConstraint(Constraint{
		Name:      "fast_proof",
		Metric:    "duration_ms",
		Operator:  "<=",
		Threshold: 1000,
	})

	fast := &metrics.MetricReport{ProofSuccess: true, DurationMs: 500}
	slow := &metrics.MetricReport{ProofSuccess: true, DurationMs: 5000}

	fastUtil := uf.Compute(fast)
	slowUtil := uf.Compute(slow)

	if fastUtil <= 0 {
		t.Error("fast proof should have positive utility")
	}

	if slowUtil != 0 {
		t.Error("slow proof should have zero utility due to constraint")
	}
}

func TestObjectiveWeights(t *testing.T) {
	// Create utility function with custom weights
	weights := ObjectiveWeights{
		ProofSuccess: 1.0,
		Speed:        0.8, // High weight on speed
		Simplicity:   0.1,
		Reusability:  0.0,
		Stability:    0.1,
	}
	uf := NewUtilityFunctionWithWeights(weights, StrategyWeightedSum)

	// Fast but complex
	fast := &metrics.MetricReport{ProofSuccess: true, DurationMs: 100, Complexity: 50}
	// Slow but simple
	slow := &metrics.MetricReport{ProofSuccess: true, DurationMs: 5000, Complexity: 10}

	// With high speed weight, fast should win
	if !uf.IsBetter(fast, slow) {
		t.Error("with high speed weight, fast should be better")
	}
}
