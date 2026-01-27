// Package synthesis provides counterexample-guided inductive synthesis (CEGIS) for proof repair.
package synthesis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/lean"
	"github.com/neurosymbolic/validator/internal/rewrite"
)

// CEGISLoop performs counterexample-guided iterative refinement.
type CEGISLoop struct {
	// Verifier checks if a candidate satisfies the specification.
	Verifier Verifier

	// RepairEngine generates repairs based on counterexamples.
	RepairEngine *RepairEngine

	// RewriteEngine for generating candidate variants.
	RewriteEngine *rewrite.Engine

	// MaxIterations limits the number of refinement iterations.
	MaxIterations int

	// MaxCandidates limits candidates explored per iteration.
	MaxCandidates int

	// Timeout for the entire CEGIS process.
	Timeout time.Duration
}

// Verifier interface for checking candidates.
type Verifier interface {
	// Verify checks if a candidate satisfies the specification.
	// Returns nil diagnostics if successful.
	Verify(ctx context.Context, spec *ir.Spec, candidate json.RawMessage) (*VerifyResult, error)
}

// VerifyResult contains the result of verification.
type VerifyResult struct {
	Success     bool
	Diagnostics []lean.EnhancedDiagnostic
	Duration    time.Duration
}

// CEGISResult contains the result of the CEGIS process.
type CEGISResult struct {
	// Success indicates if a valid candidate was found.
	Success bool

	// Candidate is the successful candidate (if any).
	Candidate json.RawMessage

	// Iterations is the number of refinement iterations performed.
	Iterations int

	// CandidatesExplored is the total number of candidates tried.
	CandidatesExplored int

	// RepairHistory records the repair actions taken.
	RepairHistory []RepairAction

	// FinalDiagnostics contains diagnostics from the last attempt.
	FinalDiagnostics []lean.EnhancedDiagnostic

	// Duration is the total time spent.
	Duration time.Duration
}

// NewCEGISLoop creates a new CEGIS loop.
func NewCEGISLoop(verifier Verifier, repairEngine *RepairEngine, rewriteEngine *rewrite.Engine) *CEGISLoop {
	return &CEGISLoop{
		Verifier:      verifier,
		RepairEngine:  repairEngine,
		RewriteEngine: rewriteEngine,
		MaxIterations: 10,
		MaxCandidates: 20,
		Timeout:       5 * time.Minute,
	}
}

// Run executes the CEGIS loop starting from an initial candidate.
func (c *CEGISLoop) Run(ctx context.Context, spec *ir.Spec, initialCandidate json.RawMessage) (*CEGISResult, error) {
	start := time.Now()

	// Apply timeout
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}

	result := &CEGISResult{
		RepairHistory: make([]RepairAction, 0),
	}

	// Priority queue of candidates to try
	candidates := []candidateEntry{{
		candidate: initialCandidate,
		score:     1.0,
		depth:     0,
	}}

	seen := make(map[string]bool)
	seen[string(initialCandidate)] = true

	for result.Iterations < c.MaxIterations && len(candidates) > 0 {
		// Check context
		if ctx.Err() != nil {
			result.Duration = time.Since(start)
			return result, ctx.Err()
		}

		// Pop best candidate
		current := candidates[0]
		candidates = candidates[1:]

		result.CandidatesExplored++

		// Verify the candidate
		verifyResult, err := c.Verifier.Verify(ctx, spec, current.candidate)
		if err != nil {
			continue // Skip verification errors
		}

		if verifyResult.Success {
			// Found a valid candidate!
			result.Success = true
			result.Candidate = current.candidate
			result.Duration = time.Since(start)
			return result, nil
		}

		// Extract counterexample information from diagnostics
		result.FinalDiagnostics = verifyResult.Diagnostics

		// Generate repairs based on diagnostics
		repairs := c.RepairEngine.GenerateRepairs(current.candidate, verifyResult.Diagnostics)

		for _, repair := range repairs {
			repairedCandidate := repair.Apply(current.candidate)
			key := string(repairedCandidate)

			if !seen[key] && result.CandidatesExplored < c.MaxCandidates {
				seen[key] = true
				candidates = append(candidates, candidateEntry{
					candidate: repairedCandidate,
					score:     repair.Confidence,
					depth:     current.depth + 1,
				})
				result.RepairHistory = append(result.RepairHistory, repair)
			}
		}

		// Also try rewrite-based candidates
		if c.RewriteEngine != nil {
			rewriteCandidates, _ := c.RewriteEngine.GenerateCandidates(current.candidate, 5)
			for _, rc := range rewriteCandidates {
				key := string(rc.Transform)
				if !seen[key] && result.CandidatesExplored < c.MaxCandidates {
					seen[key] = true
					candidates = append(candidates, candidateEntry{
						candidate: rc.Transform,
						score:     rc.Score,
						depth:     current.depth + 1,
					})
				}
			}
		}

		// Sort candidates by score (best first)
		sortCandidates(candidates)

		result.Iterations++
	}

	result.Duration = time.Since(start)
	return result, nil
}

// candidateEntry represents a candidate with metadata for prioritization.
type candidateEntry struct {
	candidate json.RawMessage
	score     float64
	depth     int
}

// sortCandidates sorts by score descending, then by depth ascending.
func sortCandidates(entries []candidateEntry) {
	for i := 0; i < len(entries)-1; i++ {
		for j := 0; j < len(entries)-i-1; j++ {
			if entries[j].score < entries[j+1].score ||
				(entries[j].score == entries[j+1].score && entries[j].depth > entries[j+1].depth) {
				entries[j], entries[j+1] = entries[j+1], entries[j]
			}
		}
	}
}

// CEGISConfig holds configuration for CEGIS.
type CEGISConfig struct {
	MaxIterations int
	MaxCandidates int
	Timeout       time.Duration
	EnableRewrite bool
}

// DefaultCEGISConfig returns default configuration.
func DefaultCEGISConfig() CEGISConfig {
	return CEGISConfig{
		MaxIterations: 10,
		MaxCandidates: 20,
		Timeout:       5 * time.Minute,
		EnableRewrite: true,
	}
}

// String returns a string representation of the CEGIS result.
func (r *CEGISResult) String() string {
	if r.Success {
		return fmt.Sprintf("CEGIS succeeded after %d iterations (%d candidates explored) in %v",
			r.Iterations, r.CandidatesExplored, r.Duration)
	}
	return fmt.Sprintf("CEGIS failed after %d iterations (%d candidates explored) in %v",
		r.Iterations, r.CandidatesExplored, r.Duration)
}
