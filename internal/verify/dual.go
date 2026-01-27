package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// DualValidator performs both empirical and formal validation.
// Formal proofs are the ultimate arbiter - empirical metrics are informational only.
type DualValidator struct {
	// FormalValidator runs Lean proofs
	FormalValidator FormalValidator

	// EmpiricalEvaluator computes empirical metrics
	EmpiricalEvaluator EmpiricalEvaluator

	// Config controls validation behavior
	Config DualValidatorConfig
}

// FormalValidator interface for running formal verification.
type FormalValidator interface {
	Validate(ctx context.Context, spec, candidate json.RawMessage) (*FormalResult, error)
}

// EmpiricalEvaluator interface for computing empirical metrics.
type EmpiricalEvaluator interface {
	Evaluate(ctx context.Context, spec, candidate json.RawMessage) (*EmpiricalResult, error)
}

// DualValidatorConfig controls validation behavior.
type DualValidatorConfig struct {
	// FormalTimeout is the max time for formal verification
	FormalTimeout time.Duration

	// EmpiricalTimeout is the max time for empirical evaluation
	EmpiricalTimeout time.Duration

	// RequireFormalSuccess requires formal proof for acceptance
	RequireFormalSuccess bool

	// EmpiricalThreshold is the min empirical score to consider
	EmpiricalThreshold float64

	// AllowEmpiricalOnly permits acceptance on empirical alone (not recommended)
	AllowEmpiricalOnly bool
}

// DefaultDualValidatorConfig returns sensible defaults.
func DefaultDualValidatorConfig() DualValidatorConfig {
	return DualValidatorConfig{
		FormalTimeout:        5 * time.Minute,
		EmpiricalTimeout:     1 * time.Minute,
		RequireFormalSuccess: true,
		EmpiricalThreshold:   0.5,
		AllowEmpiricalOnly:   false,
	}
}

// FormalResult captures formal verification outcome.
type FormalResult struct {
	Success       bool
	Certificate   *ProofCertificate
	LeanOutput    string
	Duration      time.Duration
	ProofArtifact []byte
}

// EmpiricalResult captures empirical evaluation outcome.
type EmpiricalResult struct {
	Score        float64
	Metrics      map[string]float64
	Duration     time.Duration
	TestsPassed  int
	TestsTotal   int
	ErrorMessage string
}

// DualResult combines formal and empirical results.
type DualResult struct {
	// Formal verification result
	Formal *FormalResult

	// Empirical evaluation result
	Empirical *EmpiricalResult

	// Accept is the final decision (based on formal proof)
	Accept bool

	// Reason explains the decision
	Reason string

	// FormalOnly indicates empirical was not considered
	FormalOnly bool

	// Warning flags potential issues
	Warning string

	// TotalDuration is the total validation time
	TotalDuration time.Duration
}

// NewDualValidator creates a new dual validator.
func NewDualValidator(formal FormalValidator, empirical EmpiricalEvaluator, config DualValidatorConfig) *DualValidator {
	return &DualValidator{
		FormalValidator:    formal,
		EmpiricalEvaluator: empirical,
		Config:             config,
	}
}

// Validate performs dual validation.
func (d *DualValidator) Validate(ctx context.Context, spec, candidate json.RawMessage) (*DualResult, error) {
	startTime := time.Now()
	result := &DualResult{}

	// Run formal verification first (the ultimate arbiter)
	formalCtx, formalCancel := context.WithTimeout(ctx, d.Config.FormalTimeout)
	defer formalCancel()

	formal, formalErr := d.FormalValidator.Validate(formalCtx, spec, candidate)
	if formalErr != nil {
		return nil, fmt.Errorf("formal validation failed: %w", formalErr)
	}
	result.Formal = formal

	// Run empirical evaluation (informational only)
	empCtx, empCancel := context.WithTimeout(ctx, d.Config.EmpiricalTimeout)
	defer empCancel()

	empirical, empErr := d.EmpiricalEvaluator.Evaluate(empCtx, spec, candidate)
	if empErr != nil {
		// Empirical failure is not fatal
		result.Empirical = &EmpiricalResult{
			Score:        0,
			ErrorMessage: empErr.Error(),
		}
	} else {
		result.Empirical = empirical
	}

	// Make decision based on formal proof
	result.Accept, result.Reason = d.makeDecision(result)
	result.TotalDuration = time.Since(startTime)

	return result, nil
}

func (d *DualValidator) makeDecision(result *DualResult) (bool, string) {
	// Formal proof is the ultimate arbiter
	if d.Config.RequireFormalSuccess {
		if result.Formal == nil || !result.Formal.Success {
			return false, "formal verification failed - proof required"
		}
		return true, "formal proof verified"
	}

	// If formal failed but empirical succeeds (potential gaming)
	if result.Formal != nil && !result.Formal.Success {
		if result.Empirical != nil && result.Empirical.Score > d.Config.EmpiricalThreshold {
			result.Warning = "empirical success without formal proof - potential reward hacking"
		}
		if !d.Config.AllowEmpiricalOnly {
			return false, "formal verification failed - empirical-only not allowed"
		}
	}

	// Formal success
	if result.Formal != nil && result.Formal.Success {
		return true, "formal proof verified"
	}

	// Empirical-only (not recommended)
	if d.Config.AllowEmpiricalOnly && result.Empirical != nil {
		if result.Empirical.Score >= d.Config.EmpiricalThreshold {
			result.Warning = "accepted on empirical only - formal proof not available"
			return true, "empirical threshold met (no formal proof)"
		}
		return false, "empirical score below threshold"
	}

	return false, "no valid proof or empirical result"
}

// ValidateFormalOnly performs formal validation only.
func (d *DualValidator) ValidateFormalOnly(ctx context.Context, spec, candidate json.RawMessage) (*DualResult, error) {
	startTime := time.Now()
	result := &DualResult{FormalOnly: true}

	formalCtx, formalCancel := context.WithTimeout(ctx, d.Config.FormalTimeout)
	defer formalCancel()

	formal, err := d.FormalValidator.Validate(formalCtx, spec, candidate)
	if err != nil {
		return nil, fmt.Errorf("formal validation failed: %w", err)
	}
	result.Formal = formal

	if formal.Success {
		result.Accept = true
		result.Reason = "formal proof verified"
	} else {
		result.Accept = false
		result.Reason = "formal verification failed"
	}

	result.TotalDuration = time.Since(startTime)
	return result, nil
}

// CheckGamingSignal detects potential reward hacking.
func (d *DualValidator) CheckGamingSignal(result *DualResult) *GamingSignal {
	if result == nil {
		return nil
	}

	signal := &GamingSignal{}

	// Check for empirical >> formal discrepancy
	if result.Formal != nil && result.Empirical != nil {
		if !result.Formal.Success && result.Empirical.Score > 0.8 {
			signal.HighEmpiricalNoFormal = true
			signal.Severity = "high"
			signal.Description = "high empirical score without formal proof"
		}
	}

	// Check for trivial proofs
	if result.Formal != nil && result.Formal.Success {
		if result.Formal.Certificate != nil && result.Formal.Certificate.Complexity < 5 {
			signal.TrivialProof = true
			if signal.Severity == "" {
				signal.Severity = "low"
			}
			signal.Description += "; trivial proof detected"
		}
	}

	if signal.HighEmpiricalNoFormal || signal.TrivialProof {
		return signal
	}
	return nil
}

// GamingSignal indicates potential reward hacking.
type GamingSignal struct {
	HighEmpiricalNoFormal bool
	TrivialProof          bool
	Severity              string
	Description           string
}
