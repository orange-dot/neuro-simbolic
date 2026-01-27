// Package evolution implements formally verified evolutionary self-improvement.
package evolution

import (
	"context"
	"encoding/json"
	"time"

	"github.com/neurosymbolic/validator/internal/improvement"
	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/synthesis"
)

// LoopValidator implements Validator using improvement.Loop.
type LoopValidator struct {
	// Verifier is the underlying verifier for proof checking
	Verifier synthesis.Verifier

	// LoopFactory creates improvement loops for each validation
	// If nil, uses default factory
	LoopFactory func(config *VariantConfig, verifier synthesis.Verifier) *improvement.Loop
}

// NewLoopValidator creates a new LoopValidator with the given verifier.
func NewLoopValidator(verifier synthesis.Verifier) *LoopValidator {
	return &LoopValidator{
		Verifier:    verifier,
		LoopFactory: defaultLoopFactory,
	}
}

// defaultLoopFactory creates an improvement loop from a variant config.
func defaultLoopFactory(config *VariantConfig, verifier synthesis.Verifier) *improvement.Loop {
	loopConfig := improvement.LoopConfig{
		MaxIterations:             config.MaxIterations,
		MaxCandidatesPerIteration: config.MaxCandidatesPerIter,
		ImprovementThreshold:      config.ImprovementThreshold,
		EnableCEGIS:               config.EnableCEGIS,
		EnableKnowledgeReuse:      config.EnableKnowledgeReuse,
		EnableLLM:                 config.EnableLLM,
		LLMPriority:               config.LLMPriority,
		Timeout:                   config.Timeout,
	}
	return improvement.NewLoop(verifier, loopConfig)
}

// Validate implements the Validator interface by running an improvement loop.
func (v *LoopValidator) Validate(ctx context.Context, spec *ir.Spec, config *VariantConfig) (*ValidationResult, error) {
	if spec == nil {
		return &ValidationResult{Success: false}, nil
	}

	// Use factory or default
	factory := v.LoopFactory
	if factory == nil {
		factory = defaultLoopFactory
	}

	loop := factory(config, v.Verifier)

	// Generate initial candidate from spec's step relation
	initialCandidate, err := json.Marshal(spec.Step)
	if err != nil {
		return nil, err
	}

	loopResult, err := loop.Run(ctx, spec, initialCandidate)
	if err != nil {
		return &ValidationResult{
			Success:  false,
			Duration: loopResult.Duration,
		}, err
	}

	result := &ValidationResult{
		Success:    loopResult.Success,
		ProofSteps: loopResult.Stats.SuccessfulProofs,
		Duration:   loopResult.Duration,
		Candidate:  loopResult.FinalCandidate,
	}

	// Extract complexity from final metrics if available
	if loopResult.FinalMetrics != nil {
		result.Complexity = loopResult.FinalMetrics.Complexity
	}

	return result, nil
}

// WithLoopFactory sets a custom loop factory for testing.
func (v *LoopValidator) WithLoopFactory(factory func(config *VariantConfig, verifier synthesis.Verifier) *improvement.Loop) *LoopValidator {
	v.LoopFactory = factory
	return v
}

// DirectValidator implements Validator by directly calling the verifier without
// running the full improvement loop. This is useful for simple validation scenarios.
type DirectValidator struct {
	Verifier synthesis.Verifier
}

// NewDirectValidator creates a validator that directly verifies without improvement loop.
func NewDirectValidator(verifier synthesis.Verifier) *DirectValidator {
	return &DirectValidator{Verifier: verifier}
}

// Validate implements Validator by directly verifying the spec's step relation.
func (v *DirectValidator) Validate(ctx context.Context, spec *ir.Spec, config *VariantConfig) (*ValidationResult, error) {
	if spec == nil {
		return &ValidationResult{Success: false}, nil
	}

	// Apply timeout from config
	if config != nil && config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, config.Timeout)
		defer cancel()
	}

	start := time.Now()

	// Use the step relation as the candidate
	candidate, err := json.Marshal(spec.Step)
	if err != nil {
		return nil, err
	}

	verifyResult, err := v.Verifier.Verify(ctx, spec, candidate)
	if err != nil {
		return &ValidationResult{
			Success:  false,
			Duration: time.Since(start),
		}, err
	}

	return &ValidationResult{
		Success:   verifyResult.Success,
		Duration:  verifyResult.Duration,
		Candidate: candidate,
	}, nil
}
