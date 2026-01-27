package evolution

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/internal/improvement"
	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/synthesis"
)

// mockVerifier implements synthesis.Verifier for testing
type mockVerifier struct {
	success bool
}

func (m *mockVerifier) Verify(_ context.Context, _ *ir.Spec, _ json.RawMessage) (*synthesis.VerifyResult, error) {
	return &synthesis.VerifyResult{
		Success:  m.success,
		Duration: 100 * time.Millisecond,
	}, nil
}

func TestLoopValidator_ImplementsInterface(t *testing.T) {
	var _ Validator = (*LoopValidator)(nil)
}

func TestDirectValidator_ImplementsInterface(t *testing.T) {
	var _ Validator = (*DirectValidator)(nil)
}

func TestNewLoopValidator(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewLoopValidator(verifier)

	if v == nil {
		t.Fatal("expected non-nil validator")
	}
	if v.Verifier != verifier {
		t.Error("expected verifier to be set")
	}
	if v.LoopFactory == nil {
		t.Error("expected default loop factory to be set")
	}
}

func TestLoopValidator_NilSpec(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewLoopValidator(verifier)

	config := &VariantConfig{
		MaxIterations:        1,
		MaxCandidatesPerIter: 1,
		Timeout:              10 * time.Second,
	}

	result, err := v.Validate(context.Background(), nil, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure for nil spec")
	}
}

func TestLoopValidator_WithCustomFactory(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewLoopValidator(verifier)

	factoryCalled := false
	customFactory := func(config *VariantConfig, ver synthesis.Verifier) *improvement.Loop {
		factoryCalled = true
		loopConfig := improvement.LoopConfig{
			MaxIterations:             1,
			MaxCandidatesPerIteration: 1,
			Timeout:                   1 * time.Second,
		}
		return improvement.NewLoop(ver, loopConfig)
	}

	v.WithLoopFactory(customFactory)

	spec := &ir.Spec{
		Name:  "TestSpec",
		State: "Nat",
	}

	config := &VariantConfig{
		MaxIterations: 1,
		Timeout:       1 * time.Second,
	}

	_, _ = v.Validate(context.Background(), spec, config)

	if !factoryCalled {
		t.Error("expected custom factory to be called")
	}
}

func TestNewDirectValidator(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewDirectValidator(verifier)

	if v == nil {
		t.Fatal("expected non-nil validator")
	}
	if v.Verifier != verifier {
		t.Error("expected verifier to be set")
	}
}

func TestDirectValidator_NilSpec(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewDirectValidator(verifier)

	config := &VariantConfig{
		Timeout: 10 * time.Second,
	}

	result, err := v.Validate(context.Background(), nil, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure for nil spec")
	}
}

func TestDirectValidator_Success(t *testing.T) {
	verifier := &mockVerifier{success: true}
	v := NewDirectValidator(verifier)

	spec := &ir.Spec{
		Name:  "TestSpec",
		State: "Nat",
	}

	config := &VariantConfig{
		Timeout: 10 * time.Second,
	}

	result, err := v.Validate(context.Background(), spec, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Success {
		t.Error("expected success")
	}
	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}
}

func TestDirectValidator_Failure(t *testing.T) {
	verifier := &mockVerifier{success: false}
	v := NewDirectValidator(verifier)

	spec := &ir.Spec{
		Name:  "TestSpec",
		State: "Nat",
	}

	config := &VariantConfig{
		Timeout: 10 * time.Second,
	}

	result, err := v.Validate(context.Background(), spec, config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Success {
		t.Error("expected failure")
	}
}

func TestDefaultLoopFactory(t *testing.T) {
	verifier := &mockVerifier{success: true}

	config := &VariantConfig{
		MaxIterations:        10,
		MaxCandidatesPerIter: 5,
		ImprovementThreshold: 0.01,
		EnableCEGIS:          true,
		EnableKnowledgeReuse: true,
		EnableLLM:            false,
		LLMPriority:          "combined",
		Timeout:              5 * time.Minute,
	}

	loop := defaultLoopFactory(config, verifier)

	if loop == nil {
		t.Fatal("expected non-nil loop")
	}
	if loop.Config.MaxIterations != config.MaxIterations {
		t.Errorf("expected MaxIterations %d, got %d", config.MaxIterations, loop.Config.MaxIterations)
	}
	if loop.Config.MaxCandidatesPerIteration != config.MaxCandidatesPerIter {
		t.Errorf("expected MaxCandidatesPerIteration %d, got %d", config.MaxCandidatesPerIter, loop.Config.MaxCandidatesPerIteration)
	}
	if loop.Config.EnableCEGIS != config.EnableCEGIS {
		t.Errorf("expected EnableCEGIS %v, got %v", config.EnableCEGIS, loop.Config.EnableCEGIS)
	}
}
