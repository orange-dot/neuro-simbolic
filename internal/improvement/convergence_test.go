package improvement

import (
	"testing"

	"github.com/neurosymbolic/validator/internal/metrics"
)

func TestConvergenceDetector_NewWithDefaults(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	if cd == nil {
		t.Fatal("expected non-nil detector")
	}

	config := cd.GetConfig()
	if config.WindowSize != 20 {
		t.Errorf("expected WindowSize 20, got %d", config.WindowSize)
	}
	if config.StabilityThreshold != 5 {
		t.Errorf("expected StabilityThreshold 5, got %d", config.StabilityThreshold)
	}
}

func TestConvergenceDetector_NoImprovementConvergence(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.MaxIterationsWithoutImprovement = 5
	config.MinImprovement = 0.01
	cd := NewConvergenceDetector(config)

	// Record iterations with no improvement (utility stays flat)
	for i := 0; i < 6; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
			nil,
			0.5, // Same utility each time
		)
	}

	status := cd.Check()
	if !status.Converged {
		t.Error("expected convergence after no improvement")
	}
	if status.Reason != "no_improvement" {
		t.Errorf("expected reason 'no_improvement', got %q", status.Reason)
	}
	if status.IterationsSinceImprovement < 5 {
		t.Errorf("expected at least 5 iterations since improvement, got %d", status.IterationsSinceImprovement)
	}
}

func TestConvergenceDetector_ImprovingDoesNotConverge(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.MaxIterationsWithoutImprovement = 5
	config.MinImprovement = 0.01
	config.EnableOscillationDetection = false // Disable to isolate improvement tracking
	cd := NewConvergenceDetector(config)

	// Record iterations with consistent improvement
	// Use sufficiently different durations to avoid hash collisions (bucketed by /100)
	for i := 0; i < 10; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: int64(1000 - i*100), Complexity: 10 - i},
			nil,
			0.5+float64(i)*0.02, // Utility increases each time
		)
	}

	status := cd.Check()
	if status.Converged {
		t.Errorf("should not converge while improving, reason: %s", status.Reason)
	}
	if status.IterationsSinceImprovement >= 5 {
		t.Errorf("expected iterations since improvement < 5, got %d", status.IterationsSinceImprovement)
	}
}

func TestConvergenceDetector_FrontierStability(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.StabilityThreshold = 3
	config.EnableFrontierTracking = true
	config.MaxIterationsWithoutImprovement = 100 // High so it doesn't trigger
	cd := NewConvergenceDetector(config)

	// Create a stable frontier
	stableFrontier := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
		{ProofSuccess: true, DurationMs: 200, Complexity: 5},
	}

	// Record same frontier multiple times
	for i := 0; i < 5; i++ {
		cd.RecordIteration(
			stableFrontier[0],
			stableFrontier,
			0.5+float64(i)*0.001, // Small improvements to not trigger no_improvement
		)
	}

	status := cd.Check()
	if !status.Converged {
		t.Error("expected convergence after stable frontier")
	}
	if status.Reason != "frontier_stable" {
		t.Errorf("expected reason 'frontier_stable', got %q", status.Reason)
	}
	if status.FrontierStableFor < 3 {
		t.Errorf("expected frontier stable for >= 3, got %d", status.FrontierStableFor)
	}
}

func TestConvergenceDetector_ChangingFrontierDoesNotConverge(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.StabilityThreshold = 3
	config.EnableFrontierTracking = true
	config.MaxIterationsWithoutImprovement = 100 // High so it doesn't trigger
	cd := NewConvergenceDetector(config)

	// Record different frontiers each time
	for i := 0; i < 5; i++ {
		frontier := []*metrics.MetricReport{
			{ProofSuccess: true, DurationMs: int64(100 + i*10), Complexity: 10 - i},
		}
		cd.RecordIteration(
			frontier[0],
			frontier,
			0.5+float64(i)*0.02,
		)
	}

	status := cd.Check()
	if status.Converged && status.Reason == "frontier_stable" {
		t.Error("should not converge with changing frontier")
	}
}

func TestConvergenceDetector_OscillationDetection(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.EnableOscillationDetection = true
	config.OscillationWindow = 10
	config.MaxIterationsWithoutImprovement = 100 // High so it doesn't trigger
	config.EnableFrontierTracking = false        // Disable to isolate oscillation test
	cd := NewConvergenceDetector(config)

	// Create oscillating states (A -> B -> A -> B)
	stateA := &metrics.MetricReport{ProofSuccess: true, DurationMs: 100, Complexity: 10}
	stateB := &metrics.MetricReport{ProofSuccess: true, DurationMs: 200, Complexity: 20}

	// Oscillate
	for i := 0; i < 4; i++ {
		if i%2 == 0 {
			cd.RecordIteration(stateA, nil, 0.5)
		} else {
			cd.RecordIteration(stateB, nil, 0.6)
		}
	}

	status := cd.Check()
	if !status.OscillationDetected {
		t.Error("expected oscillation to be detected")
	}
	if !status.Converged {
		t.Error("expected convergence due to oscillation")
	}
	if status.Reason != "oscillation_detected" {
		t.Errorf("expected reason 'oscillation_detected', got %q", status.Reason)
	}
}

func TestConvergenceDetector_ConvergenceScore(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.MaxIterationsWithoutImprovement = 10
	config.StabilityThreshold = 5
	cd := NewConvergenceDetector(config)

	// Initial state - no data
	status := cd.Check()
	if status.ConvergenceScore < 0 || status.ConvergenceScore > 1 {
		t.Errorf("convergence score out of range: %f", status.ConvergenceScore)
	}

	// Record some iterations with declining improvement
	for i := 0; i < 5; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
			nil,
			0.5, // No improvement
		)
	}

	status = cd.Check()
	// Should have some convergence score (not 0, not 1 yet)
	if status.ConvergenceScore <= 0 {
		t.Error("expected positive convergence score after flat iterations")
	}
}

func TestConvergenceDetector_Reset(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	// Record some data
	for i := 0; i < 5; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
			nil,
			0.5,
		)
	}

	// Reset
	cd.Reset()

	status := cd.Check()
	if status.IterationsSinceImprovement != 0 {
		t.Error("expected reset to clear iterations since improvement")
	}
	if status.Converged {
		t.Error("expected reset state to not be converged")
	}
}

func TestConvergenceDetector_AverageImprovement(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.WindowSize = 5
	cd := NewConvergenceDetector(config)

	// Record improvements: 0.1, 0.2, 0.3, 0.2, 0.1 (avg = 0.18)
	utilities := []float64{0.0, 0.1, 0.3, 0.6, 0.8, 0.9}
	for _, u := range utilities {
		cd.RecordIteration(nil, nil, u)
	}

	status := cd.Check()
	// Average should be around (0.1+0.2+0.3+0.2+0.1)/5 = 0.18
	if status.AverageImprovement < 0.1 || status.AverageImprovement > 0.25 {
		t.Errorf("expected average improvement around 0.18, got %f", status.AverageImprovement)
	}
}

func TestConvergenceDetector_WindowSizeRespected(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.WindowSize = 3
	cd := NewConvergenceDetector(config)

	// Record more iterations than window size
	for i := 0; i < 10; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: int64(100 + i)},
			nil,
			float64(i),
		)
	}

	// Check internal state is bounded
	cd.mu.RLock()
	histLen := len(cd.improvementHistory)
	cd.mu.RUnlock()

	if histLen > config.WindowSize {
		t.Errorf("improvement history exceeded window size: %d > %d", histLen, config.WindowSize)
	}
}

func TestConvergenceDetector_ConcurrentAccess(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			cd.RecordIteration(
				&metrics.MetricReport{ProofSuccess: true, DurationMs: int64(i)},
				nil,
				float64(i)*0.01,
			)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			_ = cd.Check()
		}
		done <- true
	}()

	// Wait for both
	<-done
	<-done

	// If we get here without panic/race, test passes
}

func TestConvergenceDetector_DisabledFeatures(t *testing.T) {
	config := ConvergenceConfig{
		WindowSize:                      10,
		MaxIterationsWithoutImprovement: 100, // Very high
		EnableFrontierTracking:          false,
		EnableOscillationDetection:      false,
	}
	cd := NewConvergenceDetector(config)

	// Record oscillating data that would normally trigger
	for i := 0; i < 10; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: int64(100 + (i%2)*100)},
			nil,
			0.5,
		)
	}

	status := cd.Check()
	// Should not detect oscillation since it's disabled
	if status.OscillationDetected {
		t.Error("oscillation should not be detected when disabled")
	}
}

func TestConvergenceDetector_SmallImprovementsBelowThreshold(t *testing.T) {
	config := DefaultConvergenceConfig()
	config.MinImprovement = 0.1
	config.MaxIterationsWithoutImprovement = 3
	cd := NewConvergenceDetector(config)

	// Record very small improvements (below threshold)
	for i := 0; i < 5; i++ {
		cd.RecordIteration(
			&metrics.MetricReport{ProofSuccess: true, DurationMs: 100},
			nil,
			0.5+float64(i)*0.01, // Only 0.01 improvement each time
		)
	}

	status := cd.Check()
	// Small improvements should count as "no improvement"
	if !status.Converged {
		t.Error("expected convergence when improvements are below threshold")
	}
}

func TestConvergenceDetector_FrontiersEqual(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	// Same content, different order
	a := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
		{ProofSuccess: true, DurationMs: 200, Complexity: 5},
	}
	b := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 200, Complexity: 5},
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
	}

	if !cd.frontiersEqual(a, b) {
		t.Error("expected frontiers with same content to be equal")
	}

	// Different content
	c := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
		{ProofSuccess: true, DurationMs: 300, Complexity: 5}, // Different duration
	}

	if cd.frontiersEqual(a, c) {
		t.Error("expected frontiers with different content to not be equal")
	}

	// Different sizes
	d := []*metrics.MetricReport{
		{ProofSuccess: true, DurationMs: 100, Complexity: 10},
	}

	if cd.frontiersEqual(a, d) {
		t.Error("expected frontiers with different sizes to not be equal")
	}
}

func TestConvergenceDetector_StateHash(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	m1 := &metrics.MetricReport{ProofSuccess: true, DurationMs: 100, Complexity: 10}
	m2 := &metrics.MetricReport{ProofSuccess: true, DurationMs: 100, Complexity: 10}
	m3 := &metrics.MetricReport{ProofSuccess: true, DurationMs: 200, Complexity: 10}

	hash1 := cd.computeStateHash(m1)
	hash2 := cd.computeStateHash(m2)
	hash3 := cd.computeStateHash(m3)

	if hash1 != hash2 {
		t.Error("expected same metrics to produce same hash")
	}
	if hash1 == hash3 {
		t.Error("expected different metrics to produce different hash")
	}
	if hash1 == "" {
		t.Error("expected non-empty hash")
	}
}

func TestConvergenceDetector_NilMetrics(t *testing.T) {
	cd := NewConvergenceDetector(DefaultConvergenceConfig())

	// Should handle nil gracefully
	cd.RecordIteration(nil, nil, 0.5)

	status := cd.Check()
	// Should not panic, should not be converged after one iteration
	if status.Converged {
		t.Error("should not converge after one nil iteration")
	}

	hash := cd.computeStateHash(nil)
	if hash != "" {
		t.Error("expected empty hash for nil metrics")
	}
}
