// Package synthesis provides counterexample-guided inductive synthesis (CEGIS) for proof repair.
package synthesis

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/pipeline"
)

// OrchestrationVerifier wraps pipeline.Orchestrator to implement Verifier.
type OrchestrationVerifier struct {
	Orchestrator *pipeline.Orchestrator
}

// NewOrchestrationVerifier creates a new OrchestrationVerifier.
func NewOrchestrationVerifier(orchestrator *pipeline.Orchestrator) *OrchestrationVerifier {
	return &OrchestrationVerifier{Orchestrator: orchestrator}
}

// Verify implements the Verifier interface by delegating to the pipeline Orchestrator.
func (v *OrchestrationVerifier) Verify(ctx context.Context, spec *ir.Spec, candidate json.RawMessage) (*VerifyResult, error) {
	if v.Orchestrator == nil {
		return nil, fmt.Errorf("orchestrator is nil")
	}

	if spec == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	// Build IR document from spec + candidate
	var transform ir.Expr
	if err := json.Unmarshal(candidate, &transform); err != nil {
		return nil, fmt.Errorf("unmarshaling candidate: %w", err)
	}

	doc := &ir.Document{
		Spec: *spec,
		Candidate: ir.Candidate{
			Name:      spec.Name + "Candidate",
			Transform: transform,
		},
		Proof: ir.Proof{
			Name: spec.Name + "Proof",
			Auto: true,
		},
	}

	result, err := v.Orchestrator.Validate(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("orchestrator validation failed: %w", err)
	}

	return &VerifyResult{
		Success:     result.Success,
		Diagnostics: result.Diagnostics,
		Duration:    result.Duration,
	}, nil
}
