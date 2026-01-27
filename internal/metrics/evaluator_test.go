package metrics

import (
	"testing"
)

func TestParetoDominance(t *testing.T) {
	eval := NewEvaluator()

	// a dominates b (better on all metrics)
	a := &MetricReport{
		ProofSuccess: true,
		DurationMs:   100,
		ProofSteps:   50,
		Complexity:   10,
		ReuseRatio:   0.5,
		ErrorCount:   0,
	}
	b := &MetricReport{
		ProofSuccess: true,
		DurationMs:   200,
		ProofSteps:   100,
		Complexity:   20,
		ReuseRatio:   0.3,
		ErrorCount:   2,
	}

	result := eval.Compare(a, b)
	if result != BetterThan {
		t.Errorf("expected a to dominate b, got %s", result)
	}

	result = eval.Compare(b, a)
	if result != WorseThan {
		t.Errorf("expected b to be dominated by a, got %s", result)
	}
}

func TestParetoIncomparable(t *testing.T) {
	eval := NewEvaluator()

	// a is better on some metrics, b is better on others
	a := &MetricReport{
		ProofSuccess: true,
		DurationMs:   100,  // better
		ProofSteps:   100,  // worse
		Complexity:   10,
		ReuseRatio:   0.5,
		ErrorCount:   0,
	}
	b := &MetricReport{
		ProofSuccess: true,
		DurationMs:   200,  // worse
		ProofSteps:   50,   // better
		Complexity:   10,
		ReuseRatio:   0.5,
		ErrorCount:   0,
	}

	result := eval.Compare(a, b)
	if result != Incomparable {
		t.Errorf("expected incomparable, got %s", result)
	}
}

func TestShouldAcceptNoBaseline(t *testing.T) {
	eval := NewEvaluator()

	report := &MetricReport{
		ProofSuccess: true,
		DurationMs:   100,
	}

	decision := eval.ShouldAccept(report, nil)
	if !decision.Accept {
		t.Error("should accept when no baseline and proof succeeds")
	}

	failedReport := &MetricReport{
		ProofSuccess: false,
	}
	decision = eval.ShouldAccept(failedReport, nil)
	if decision.Accept {
		t.Error("should not accept failed proof with no baseline")
	}
}

func TestWeightedScore(t *testing.T) {
	eval := NewEvaluator()

	good := &MetricReport{
		ProofSuccess: true,
		DurationMs:   100,
		ProofSteps:   50,
		Complexity:   5,
		ReuseRatio:   0.8,
		ErrorCount:   0,
	}

	bad := &MetricReport{
		ProofSuccess: false,
		DurationMs:   50000,
		ProofSteps:   5000,
		Complexity:   80,
		ReuseRatio:   0.0,
		ErrorCount:   5,
	}

	goodScore := eval.WeightedScore(good)
	badScore := eval.WeightedScore(bad)

	if goodScore <= badScore {
		t.Errorf("good score (%f) should be higher than bad score (%f)", goodScore, badScore)
	}
}

func TestParetoFrontier(t *testing.T) {
	eval := NewEvaluator()

	reports := []*MetricReport{
		{ProofSuccess: true, DurationMs: 100, ProofSteps: 100},   // frontier (best duration among successful)
		{ProofSuccess: true, DurationMs: 200, ProofSteps: 50},    // frontier (best steps among successful)
		{ProofSuccess: true, DurationMs: 300, ProofSteps: 300},   // dominated by first
		{ProofSuccess: true, DurationMs: 250, ProofSteps: 250},   // dominated by first
	}

	frontier := eval.ParetoFrontier(reports)

	// Expect 2 reports on frontier (the first two - they are incomparable)
	if len(frontier) != 2 {
		t.Errorf("expected 2 reports on frontier, got %d", len(frontier))
	}
}
