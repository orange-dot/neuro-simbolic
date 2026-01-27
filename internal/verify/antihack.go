package verify

import (
	"fmt"
	"sync"
	"time"
)

// AntiHackChecker prevents reward hacking in evolutionary optimization.
type AntiHackChecker struct {
	// MinProofComplexity is the minimum acceptable proof complexity
	MinProofComplexity int

	// MaxEmpiricalFormalRatio is the max ratio of empirical to formal success
	MaxEmpiricalFormalRatio float64

	// MinEmpiricalForGaming is the minimum empirical score required to trigger
	// the empirical gaming check. This prevents false positives when empirical
	// is low but happens to exceed formal ratio. Default 0.87 (87%).
	MinEmpiricalForGaming float64

	// RequireNovelCapability requires variants to prove something parents couldn't
	RequireNovelCapability bool

	// MinNoveltyScore is the minimum novelty score required
	MinNoveltyScore float64

	// MaxTrivialProofRatio is the max fraction of trivial proofs allowed
	MaxTrivialProofRatio float64

	// Violations tracks detected gaming attempts
	Violations []Violation

	mu sync.RWMutex
}

// Violation records a detected gaming attempt.
type Violation struct {
	Type        ViolationType
	VariantID   string
	Description string
	Severity    string
	Timestamp   time.Time
	Blocked     bool
}

// ViolationType categorizes violations.
type ViolationType string

const (
	ViolationNoProof           ViolationType = "no_proof"
	ViolationTrivialProofs     ViolationType = "trivial_proofs"
	ViolationEmpiricalGaming   ViolationType = "empirical_gaming"
	ViolationNoNovelty         ViolationType = "no_novelty"
	ViolationSuspiciousPattern ViolationType = "suspicious_pattern"
)

// DefaultAntiHackChecker returns a checker with sensible defaults.
func DefaultAntiHackChecker() *AntiHackChecker {
	return &AntiHackChecker{
		MinProofComplexity:      10,
		MaxEmpiricalFormalRatio: 1.5,
		MinEmpiricalForGaming:   0.87, // Require 87%+ empirical to trigger gaming detection
		RequireNovelCapability:  true,
		MinNoveltyScore:         0.1,
		MaxTrivialProofRatio:    0.5,
		Violations:              make([]Violation, 0),
	}
}

// CheckVariant validates a variant against anti-hacking rules.
func (c *AntiHackChecker) CheckVariant(variantID string, result *AntiHackInput) *AntiHackResult {
	violations := make([]Violation, 0)

	// Rule 1: No proof = no fitness
	if result.FormalSuccess == 0 && result.TotalSpecs > 0 {
		v := Violation{
			Type:        ViolationNoProof,
			VariantID:   variantID,
			Description: "no successful formal proofs",
			Severity:    "critical",
			Timestamp:   time.Now(),
			Blocked:     true,
		}
		violations = append(violations, v)
	}

	// Rule 2: Empirical >> Formal = gaming signal
	// Only trigger if empirical score is high enough (>=87%) to avoid false positives
	// when both scores are low but ratio happens to exceed threshold
	if result.FormalSuccessRate > 0 && result.EmpiricalScore >= c.MinEmpiricalForGaming {
		ratio := result.EmpiricalScore / result.FormalSuccessRate
		if ratio > c.MaxEmpiricalFormalRatio {
			v := Violation{
				Type:        ViolationEmpiricalGaming,
				VariantID:   variantID,
				Description: fmt.Sprintf("empirical/formal ratio %.2f exceeds threshold %.2f (empirical=%.2f, formal=%.2f)", ratio, c.MaxEmpiricalFormalRatio, result.EmpiricalScore, result.FormalSuccessRate),
				Severity:    "high",
				Timestamp:   time.Now(),
				Blocked:     true,
			}
			violations = append(violations, v)
		}
	}

	// Rule 3: Min difficulty threshold
	if result.AvgProofComplexity < float64(c.MinProofComplexity) && result.FormalSuccess > 0 {
		trivialRatio := float64(result.TrivialProofCount) / float64(result.FormalSuccess)
		if trivialRatio > c.MaxTrivialProofRatio {
			v := Violation{
				Type:        ViolationTrivialProofs,
				VariantID:   variantID,
				Description: fmt.Sprintf("%.0f%% of proofs are trivial (complexity < %d)", trivialRatio*100, c.MinProofComplexity),
				Severity:    "medium",
				Timestamp:   time.Now(),
				Blocked:     trivialRatio > 0.8, // Only block if mostly trivial
			}
			violations = append(violations, v)
		}
	}

	// Rule 4: Require novel capability
	if c.RequireNovelCapability && result.NovelCapabilityCount == 0 && result.Generation > 0 {
		v := Violation{
			Type:        ViolationNoNovelty,
			VariantID:   variantID,
			Description: "no novel capabilities demonstrated compared to parents",
			Severity:    "medium",
			Timestamp:   time.Now(),
			Blocked:     false, // Warning, not blocking
		}
		violations = append(violations, v)
	}

	// Rule 5: Check novelty score (use ProofNoveltyScore if available, fallback to NoveltyScore)
	noveltyScore := result.ProofNoveltyScore
	if noveltyScore == 0 && result.NoveltyScore > 0 {
		noveltyScore = result.NoveltyScore // Backward compatibility
	}
	if noveltyScore < c.MinNoveltyScore && result.Generation > 0 {
		v := Violation{
			Type:        ViolationNoNovelty,
			VariantID:   variantID,
			Description: fmt.Sprintf("proof novelty score %.2f below minimum %.2f", noveltyScore, c.MinNoveltyScore),
			Severity:    "low",
			Timestamp:   time.Now(),
			Blocked:     false,
		}
		violations = append(violations, v)
	}

	// Store violations
	c.mu.Lock()
	c.Violations = append(c.Violations, violations...)
	c.mu.Unlock()

	// Build result
	return &AntiHackResult{
		Passed:     !hasBlockingViolation(violations),
		Violations: violations,
		Blocked:    hasBlockingViolation(violations),
		Reason:     buildReason(violations),
	}
}

// AntiHackInput contains the data needed for anti-hack checking.
type AntiHackInput struct {
	FormalSuccess        int
	FormalSuccessRate    float64
	EmpiricalScore       float64
	TotalSpecs           int
	AvgProofComplexity   float64
	TrivialProofCount    int
	NovelCapabilityCount int
	NoveltyScore         float64 // Deprecated: use ProofNoveltyScore
	ProofNoveltyScore    float64 // Novelty based on proof capabilities
	Generation           int
}

// AntiHackResult contains the outcome of anti-hack checking.
type AntiHackResult struct {
	Passed     bool
	Violations []Violation
	Blocked    bool
	Reason     string
}

func hasBlockingViolation(violations []Violation) bool {
	for _, v := range violations {
		if v.Blocked {
			return true
		}
	}
	return false
}

func buildReason(violations []Violation) string {
	if len(violations) == 0 {
		return "all anti-hack checks passed"
	}

	blocked := make([]string, 0)
	warnings := make([]string, 0)

	for _, v := range violations {
		if v.Blocked {
			blocked = append(blocked, v.Description)
		} else {
			warnings = append(warnings, v.Description)
		}
	}

	reason := ""
	if len(blocked) > 0 {
		reason = fmt.Sprintf("BLOCKED: %v", blocked)
	}
	if len(warnings) > 0 {
		if reason != "" {
			reason += "; "
		}
		reason += fmt.Sprintf("WARNINGS: %v", warnings)
	}
	return reason
}

// GetViolationsByType returns violations of a specific type.
func (c *AntiHackChecker) GetViolationsByType(vtype ViolationType) []Violation {
	result := make([]Violation, 0)
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, v := range c.Violations {
		if v.Type == vtype {
			result = append(result, v)
		}
	}
	return result
}

// GetBlockedVariants returns IDs of variants that were blocked.
func (c *AntiHackChecker) GetBlockedVariants() []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, v := range c.Violations {
		if v.Blocked && !seen[v.VariantID] {
			seen[v.VariantID] = true
			result = append(result, v.VariantID)
		}
	}
	return result
}

// ClearViolations removes all recorded violations.
func (c *AntiHackChecker) ClearViolations() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Violations = make([]Violation, 0)
}

// Summary returns a summary of all violations.
func (c *AntiHackChecker) Summary() *AntiHackSummary {
	c.mu.RLock()
	defer c.mu.RUnlock()
	summary := &AntiHackSummary{
		TotalViolations:  len(c.Violations),
		BlockedCount:     0,
		ViolationsByType: make(map[ViolationType]int),
	}

	for _, v := range c.Violations {
		summary.ViolationsByType[v.Type]++
		if v.Blocked {
			summary.BlockedCount++
		}
	}

	return summary
}

// AntiHackSummary summarizes anti-hack statistics.
type AntiHackSummary struct {
	TotalViolations  int
	BlockedCount     int
	ViolationsByType map[ViolationType]int
}
