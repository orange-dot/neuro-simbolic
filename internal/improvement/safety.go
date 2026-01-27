// Package improvement provides the self-improvement loop with safety guarantees.
package improvement

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/neurosymbolic/validator/internal/metrics"
)

// SafetyChecker enforces safety invariants before accepting changes.
type SafetyChecker struct {
	mu sync.RWMutex

	// Invariants to check before accepting a candidate.
	Invariants []SafetyInvariant

	// History of accepted states for rollback.
	History []SafetySnapshot

	// MaxHistorySize limits history depth.
	MaxHistorySize int

	// StrictMode fails on any invariant violation (vs. warning).
	StrictMode bool
}

// SafetyInvariant defines a property that must hold after any change.
type SafetyInvariant interface {
	// Name returns the invariant name.
	Name() string

	// Check verifies the invariant holds.
	// Returns nil if satisfied, error describing violation otherwise.
	Check(before, after *SafetyState) error

	// Severity indicates how critical this invariant is.
	Severity() InvariantSeverity
}

// InvariantSeverity indicates how critical a violation is.
type InvariantSeverity string

const (
	// SeverityCritical blocks the change entirely.
	SeverityCritical InvariantSeverity = "critical"
	// SeverityWarning allows the change but logs a warning.
	SeverityWarning InvariantSeverity = "warning"
	// SeverityInfo is informational only.
	SeverityInfo InvariantSeverity = "info"
)

// SafetyState captures the system state for invariant checking.
type SafetyState struct {
	// Candidate is the current candidate transform (JSON).
	Candidate json.RawMessage `json:"candidate"`

	// Metrics from the most recent validation.
	Metrics *metrics.MetricReport `json:"metrics"`

	// SpecName identifies the specification.
	SpecName string `json:"spec_name"`

	// Timestamp when this state was recorded.
	Timestamp time.Time `json:"timestamp"`

	// Metadata holds additional state information.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SafetySnapshot is a historical state for rollback.
type SafetySnapshot struct {
	State     *SafetyState `json:"state"`
	Timestamp time.Time    `json:"timestamp"`
	Reason    string       `json:"reason"`
}

// CheckResult contains the result of safety checking.
type CheckResult struct {
	// Safe indicates if all critical invariants passed.
	Safe bool `json:"safe"`

	// Violations lists all invariant violations.
	Violations []InvariantViolation `json:"violations,omitempty"`

	// Warnings lists non-critical issues.
	Warnings []InvariantViolation `json:"warnings,omitempty"`

	// Duration is how long the check took.
	Duration time.Duration `json:"duration"`
}

// InvariantViolation describes a safety invariant violation.
type InvariantViolation struct {
	InvariantName string            `json:"invariant_name"`
	Severity      InvariantSeverity `json:"severity"`
	Message       string            `json:"message"`
	Details       map[string]interface{} `json:"details,omitempty"`
}

// NewSafetyChecker creates a safety checker with default invariants.
func NewSafetyChecker() *SafetyChecker {
	return &SafetyChecker{
		Invariants:     defaultInvariants(),
		History:        make([]SafetySnapshot, 0),
		MaxHistorySize: 100,
		StrictMode:     true,
	}
}

// defaultInvariants returns the standard safety invariants.
func defaultInvariants() []SafetyInvariant {
	return []SafetyInvariant{
		&NoRegressionInvariant{},
		&MonotonicImprovementInvariant{},
		&ProofValidityInvariant{},
		&ComplexityBoundInvariant{MaxComplexity: 200},
		&PerformanceBoundInvariant{MaxDurationMs: 300000}, // 5 minutes
	}
}

// Check verifies all safety invariants.
func (sc *SafetyChecker) Check(before, after *SafetyState) *CheckResult {
	start := time.Now()
	result := &CheckResult{
		Safe:       true,
		Violations: make([]InvariantViolation, 0),
		Warnings:   make([]InvariantViolation, 0),
	}

	sc.mu.RLock()
	invariants := sc.Invariants
	strictMode := sc.StrictMode
	sc.mu.RUnlock()

	for _, inv := range invariants {
		err := inv.Check(before, after)
		if err != nil {
			violation := InvariantViolation{
				InvariantName: inv.Name(),
				Severity:      inv.Severity(),
				Message:       err.Error(),
			}

			switch inv.Severity() {
			case SeverityCritical:
				result.Safe = false
				result.Violations = append(result.Violations, violation)
			case SeverityWarning:
				if strictMode {
					result.Safe = false
					result.Violations = append(result.Violations, violation)
				} else {
					result.Warnings = append(result.Warnings, violation)
				}
			case SeverityInfo:
				result.Warnings = append(result.Warnings, violation)
			}
		}
	}

	result.Duration = time.Since(start)
	return result
}

// RecordState saves the current state to history.
func (sc *SafetyChecker) RecordState(state *SafetyState, reason string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	snapshot := SafetySnapshot{
		State:     state,
		Timestamp: time.Now(),
		Reason:    reason,
	}

	sc.History = append(sc.History, snapshot)

	// Trim history if too large
	if len(sc.History) > sc.MaxHistorySize {
		sc.History = sc.History[len(sc.History)-sc.MaxHistorySize:]
	}
}

// GetLastSafeState returns the most recent safe state.
func (sc *SafetyChecker) GetLastSafeState() *SafetyState {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	if len(sc.History) == 0 {
		return nil
	}
	return sc.History[len(sc.History)-1].State
}

// Rollback reverts to the last safe state.
func (sc *SafetyChecker) Rollback() *SafetyState {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	if len(sc.History) == 0 {
		return nil
	}

	// Pop the last state (current) and return the one before
	if len(sc.History) > 1 {
		sc.History = sc.History[:len(sc.History)-1]
	}

	return sc.History[len(sc.History)-1].State
}

// AddInvariant adds a custom safety invariant.
func (sc *SafetyChecker) AddInvariant(inv SafetyInvariant) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.Invariants = append(sc.Invariants, inv)
}

// RemoveInvariant removes an invariant by name.
func (sc *SafetyChecker) RemoveInvariant(name string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	for i, inv := range sc.Invariants {
		if inv.Name() == name {
			sc.Invariants = append(sc.Invariants[:i], sc.Invariants[i+1:]...)
			return
		}
	}
}

// --- Built-in Invariants ---

// NoRegressionInvariant ensures proof success doesn't regress.
type NoRegressionInvariant struct{}

func (n *NoRegressionInvariant) Name() string { return "no_regression" }

func (n *NoRegressionInvariant) Severity() InvariantSeverity { return SeverityCritical }

func (n *NoRegressionInvariant) Check(before, after *SafetyState) error {
	// If before was successful and after is not, that's a regression
	if before != nil && before.Metrics != nil && before.Metrics.ProofSuccess {
		if after == nil || after.Metrics == nil || !after.Metrics.ProofSuccess {
			return fmt.Errorf("proof success regressed: was successful, now failed")
		}
	}
	return nil
}

// MonotonicImprovementInvariant ensures metrics don't get significantly worse.
type MonotonicImprovementInvariant struct {
	// AllowedRegression is the maximum allowed regression percentage (0-1).
	AllowedRegression float64
}

func (m *MonotonicImprovementInvariant) Name() string { return "monotonic_improvement" }

func (m *MonotonicImprovementInvariant) Severity() InvariantSeverity { return SeverityWarning }

func (m *MonotonicImprovementInvariant) Check(before, after *SafetyState) error {
	if before == nil || before.Metrics == nil || after == nil || after.Metrics == nil {
		return nil
	}

	allowedReg := m.AllowedRegression
	if allowedReg == 0 {
		allowedReg = 0.1 // Default 10% regression allowed
	}

	// Check duration regression
	if before.Metrics.DurationMs > 0 && after.Metrics.DurationMs > 0 {
		threshold := float64(before.Metrics.DurationMs) * (1 + allowedReg)
		if float64(after.Metrics.DurationMs) > threshold {
			return fmt.Errorf("duration regressed beyond threshold: %dms -> %dms (max allowed: %.0fms)",
				before.Metrics.DurationMs, after.Metrics.DurationMs, threshold)
		}
	}

	// Check complexity regression
	if before.Metrics.Complexity > 0 && after.Metrics.Complexity > 0 {
		threshold := float64(before.Metrics.Complexity) * (1 + allowedReg)
		if float64(after.Metrics.Complexity) > threshold {
			return fmt.Errorf("complexity regressed beyond threshold: %d -> %d (max allowed: %.0f)",
				before.Metrics.Complexity, after.Metrics.Complexity, threshold)
		}
	}

	return nil
}

// ProofValidityInvariant ensures the proof is valid.
type ProofValidityInvariant struct{}

func (p *ProofValidityInvariant) Name() string { return "proof_validity" }

func (p *ProofValidityInvariant) Severity() InvariantSeverity { return SeverityCritical }

func (p *ProofValidityInvariant) Check(before, after *SafetyState) error {
	if after == nil || after.Metrics == nil {
		return fmt.Errorf("no metrics available for proof validity check")
	}

	if !after.Metrics.ProofSuccess {
		return fmt.Errorf("proof is not valid: verification failed")
	}

	return nil
}

// ComplexityBoundInvariant ensures complexity stays within bounds.
type ComplexityBoundInvariant struct {
	MaxComplexity int
}

func (c *ComplexityBoundInvariant) Name() string { return "complexity_bound" }

func (c *ComplexityBoundInvariant) Severity() InvariantSeverity { return SeverityWarning }

func (c *ComplexityBoundInvariant) Check(before, after *SafetyState) error {
	if after == nil || after.Metrics == nil {
		return nil
	}

	if c.MaxComplexity > 0 && after.Metrics.Complexity > c.MaxComplexity {
		return fmt.Errorf("complexity %d exceeds maximum %d", after.Metrics.Complexity, c.MaxComplexity)
	}

	return nil
}

// PerformanceBoundInvariant ensures proofs complete within time bounds.
type PerformanceBoundInvariant struct {
	MaxDurationMs int64
}

func (p *PerformanceBoundInvariant) Name() string { return "performance_bound" }

func (p *PerformanceBoundInvariant) Severity() InvariantSeverity { return SeverityWarning }

func (p *PerformanceBoundInvariant) Check(before, after *SafetyState) error {
	if after == nil || after.Metrics == nil {
		return nil
	}

	if p.MaxDurationMs > 0 && after.Metrics.DurationMs > p.MaxDurationMs {
		return fmt.Errorf("duration %dms exceeds maximum %dms", after.Metrics.DurationMs, p.MaxDurationMs)
	}

	return nil
}

// CustomInvariant allows defining custom invariants via a check function.
type CustomInvariant struct {
	InvariantName     string
	InvariantSeverity InvariantSeverity
	CheckFunc         func(before, after *SafetyState) error
}

func (c *CustomInvariant) Name() string                                 { return c.InvariantName }
func (c *CustomInvariant) Severity() InvariantSeverity                  { return c.InvariantSeverity }
func (c *CustomInvariant) Check(before, after *SafetyState) error       { return c.CheckFunc(before, after) }

// NewCustomInvariant creates a custom invariant.
func NewCustomInvariant(name string, severity InvariantSeverity, checkFunc func(before, after *SafetyState) error) *CustomInvariant {
	return &CustomInvariant{
		InvariantName:     name,
		InvariantSeverity: severity,
		CheckFunc:         checkFunc,
	}
}
