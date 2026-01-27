package synthesis

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/lean"
	"github.com/neurosymbolic/validator/internal/metrics"
	"github.com/neurosymbolic/validator/internal/pipeline"
)

// mockOrchestrator creates a minimal orchestrator for testing.
// In real tests, you would use the actual orchestrator with a test Lean project.
type mockValidationResult struct {
	Success     bool
	Diagnostics []lean.EnhancedDiagnostic
	Duration    time.Duration
	Metrics     *metrics.MetricReport
}

func TestOrchestrationVerifier_NilOrchestrator(t *testing.T) {
	v := &OrchestrationVerifier{Orchestrator: nil}

	spec := &ir.Spec{
		Name:  "TestSpec",
		State: "Nat",
	}
	candidate := json.RawMessage(`{"var": "s"}`)

	_, err := v.Verify(context.Background(), spec, candidate)
	if err == nil {
		t.Error("expected error for nil orchestrator")
	}
}

func TestOrchestrationVerifier_NilSpec(t *testing.T) {
	// Create a minimal orchestrator config
	cfg := pipeline.Config{
		LeanProjectDir: "../../validation",
		StoreDir:       t.TempDir(),
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	v := NewOrchestrationVerifier(orchestrator)

	candidate := json.RawMessage(`{"var": "s"}`)

	_, err = v.Verify(context.Background(), nil, candidate)
	if err == nil {
		t.Error("expected error for nil spec")
	}
}

func TestOrchestrationVerifier_InvalidCandidate(t *testing.T) {
	// Create a minimal orchestrator config
	cfg := pipeline.Config{
		LeanProjectDir: "../../validation",
		StoreDir:       t.TempDir(),
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	v := NewOrchestrationVerifier(orchestrator)

	spec := &ir.Spec{
		Name:  "TestSpec",
		State: "Nat",
	}
	// Invalid JSON
	candidate := json.RawMessage(`{invalid json}`)

	_, err = v.Verify(context.Background(), spec, candidate)
	if err == nil {
		t.Error("expected error for invalid candidate JSON")
	}
}

func TestNewOrchestrationVerifier(t *testing.T) {
	cfg := pipeline.Config{
		LeanProjectDir: "../../validation",
		StoreDir:       t.TempDir(),
	}
	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		t.Skipf("skipping test: could not create orchestrator: %v", err)
	}

	v := NewOrchestrationVerifier(orchestrator)

	if v == nil {
		t.Error("expected non-nil verifier")
	}
	if v.Orchestrator != orchestrator {
		t.Error("expected orchestrator to be set")
	}
}

func TestOrchestrationVerifier_ImplementsInterface(t *testing.T) {
	// Compile-time check that OrchestrationVerifier implements Verifier
	var _ Verifier = (*OrchestrationVerifier)(nil)
}
