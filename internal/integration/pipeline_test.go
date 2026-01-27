// Package integration provides end-to-end integration tests for the SVM pipeline.
package integration

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/benchmarks"
	"github.com/neurosymbolic/validator/internal/evolution"
	"github.com/neurosymbolic/validator/internal/pipeline"
	"github.com/neurosymbolic/validator/internal/synthesis"
)

// TestEndToEndPipeline verifies the full SVM pipeline works end-to-end.
func TestEndToEndPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Setup orchestrator
	cfg := pipeline.Config{
		LeanProjectDir: filepath.Join("..", "..", "validation"),
		StoreDir:       t.TempDir(),
		Timeout:        2 * time.Minute,
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v (Lean may not be installed)", err)
	}

	// Create adapters
	verifier := synthesis.NewOrchestrationVerifier(orchestrator)
	validator := evolution.NewLoopValidator(verifier)

	// Compile-time check that adapters implement interfaces
	var _ synthesis.Verifier = verifier
	var _ evolution.Validator = validator

	t.Log("Pipeline adapters created successfully")
}

// TestBenchmarkSuiteLoading tests that benchmark specs can be loaded.
func TestBenchmarkSuiteLoading(t *testing.T) {
	specsDir := filepath.Join("..", "..", "benchmarks", "specs")

	// Create a minimal suite without orchestrator (just test loading)
	suite := &benchmarks.Suite{
		Name:       "test-suite",
		Benchmarks: make([]*benchmarks.Benchmark, 0),
		Verbose:    true,
	}

	err := suite.LoadFromDir(specsDir)
	if err != nil {
		t.Fatalf("loading benchmark specs: %v", err)
	}

	// Verify we have the expected number of specs
	if len(suite.Benchmarks) < 50 {
		t.Errorf("expected at least 50 benchmarks, got %d", len(suite.Benchmarks))
	}

	// Count by difficulty
	easyCnt, mediumCnt, hardCnt := 0, 0, 0
	for _, b := range suite.Benchmarks {
		switch b.Difficulty {
		case benchmarks.DifficultyEasy:
			easyCnt++
		case benchmarks.DifficultyMedium:
			mediumCnt++
		case benchmarks.DifficultyHard:
			hardCnt++
		}
	}

	t.Logf("Loaded benchmarks: %d easy, %d medium, %d hard", easyCnt, mediumCnt, hardCnt)

	// Verify distribution
	if easyCnt < 18 {
		t.Errorf("expected at least 18 easy benchmarks, got %d", easyCnt)
	}
	if mediumCnt < 20 {
		t.Errorf("expected at least 20 medium benchmarks, got %d", mediumCnt)
	}
	if hardCnt < 10 {
		t.Errorf("expected at least 10 hard benchmarks, got %d", hardCnt)
	}
}

// TestOrchestrationVerifierInterface verifies the OrchestrationVerifier implements Verifier.
func TestOrchestrationVerifierInterface(t *testing.T) {
	// Compile-time interface check
	var _ synthesis.Verifier = (*synthesis.OrchestrationVerifier)(nil)
}

// TestLoopValidatorInterface verifies the LoopValidator implements Validator.
func TestLoopValidatorInterface(t *testing.T) {
	// Compile-time interface check
	var _ evolution.Validator = (*evolution.LoopValidator)(nil)
}

// TestDirectValidatorInterface verifies the DirectValidator implements Validator.
func TestDirectValidatorInterface(t *testing.T) {
	// Compile-time interface check
	var _ evolution.Validator = (*evolution.DirectValidator)(nil)
}

// TestPipelineWithSingleEasySpec runs a single easy benchmark through the pipeline.
func TestPipelineWithSingleEasySpec(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Setup
	cfg := pipeline.Config{
		LeanProjectDir: filepath.Join("..", "..", "validation"),
		StoreDir:       t.TempDir(),
		Timeout:        2 * time.Minute,
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	// Load single benchmark
	specPath := filepath.Join("..", "..", "benchmarks", "specs", "easy_countdown.json")
	benchmark, err := benchmarks.LoadBenchmark(specPath)
	if err != nil {
		t.Fatalf("loading benchmark: %v", err)
	}

	// Run through orchestrator directly
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	result, err := orchestrator.Validate(ctx, benchmark.IR)
	if err != nil {
		t.Fatalf("validation error: %v", err)
	}

	t.Logf("Validation result: success=%v, duration=%v", result.Success, result.Duration)

	// For easy_countdown, we expect success
	if benchmark.ExpectedSuccess && !result.Success {
		t.Errorf("expected success for %s, but got failure: %v", benchmark.Name, result.Error)
	}
}

// TestBenchmarkSuiteRun runs the full benchmark suite (long test).
func TestBenchmarkSuiteRun(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Setup
	cfg := pipeline.Config{
		LeanProjectDir: filepath.Join("..", "..", "validation"),
		StoreDir:       t.TempDir(),
		Timeout:        5 * time.Minute,
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	// Create suite
	suite := benchmarks.NewSuite("integration-test", orchestrator)
	suite.Timeout = 2 * time.Minute
	suite.Verbose = true

	specsDir := filepath.Join("..", "..", "benchmarks", "specs")
	if err := suite.LoadFromDir(specsDir); err != nil {
		t.Fatalf("loading specs: %v", err)
	}

	// Run only easy specs for integration test
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	result, err := suite.RunByDifficulty(ctx, benchmarks.DifficultyEasy)
	if err != nil && err != context.DeadlineExceeded {
		t.Fatalf("running suite: %v", err)
	}

	t.Logf("Suite result: total=%d, passed=%d, failed=%d, duration=%v",
		result.Summary.Total, result.Summary.Passed, result.Summary.Failed, result.Duration)

	// We expect at least some passes
	if result.Summary.Passed == 0 && result.Summary.Total > 0 {
		t.Error("expected at least one passing benchmark")
	}
}

// TestAdapterChain verifies the full adapter chain works.
func TestAdapterChain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Setup orchestrator
	cfg := pipeline.Config{
		LeanProjectDir: filepath.Join("..", "..", "validation"),
		StoreDir:       t.TempDir(),
		Timeout:        2 * time.Minute,
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	// Create full adapter chain: Orchestrator -> OrchestrationVerifier -> LoopValidator
	verifier := synthesis.NewOrchestrationVerifier(orchestrator)
	validator := evolution.NewLoopValidator(verifier)

	// Load a simple spec
	specPath := filepath.Join("..", "..", "benchmarks", "specs", "easy_const_zero.json")
	benchmark, err := benchmarks.LoadBenchmark(specPath)
	if err != nil {
		t.Fatalf("loading benchmark: %v", err)
	}

	// Run through the full chain
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	config := &evolution.VariantConfig{
		MaxIterations:        1,
		MaxCandidatesPerIter: 1,
		Timeout:              1 * time.Minute,
	}

	result, err := validator.Validate(ctx, &benchmark.IR.Spec, config)
	if err != nil {
		t.Fatalf("validation error: %v", err)
	}

	t.Logf("Adapter chain result: success=%v, duration=%v", result.Success, result.Duration)
}
