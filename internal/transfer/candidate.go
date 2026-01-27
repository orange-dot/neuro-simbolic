// Package transfer provides proof transfer capabilities for adapting proofs between similar specifications.
package transfer

import (
	"sort"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// TransferCandidate represents a proof that can potentially be transferred to a new specification.
type TransferCandidate struct {
	// ProofNode is the knowledge graph node containing the proof.
	ProofNode *knowledge.Node `json:"proof_node"`

	// SpecNode is the knowledge graph node containing the original spec.
	SpecNode *knowledge.Node `json:"spec_node"`

	// ProofContent is the parsed proof content.
	ProofContent *knowledge.ProofContent `json:"proof_content"`

	// SpecContent is the parsed specification content.
	SpecContent *knowledge.SpecContent `json:"spec_content"`

	// Similarity is the similarity score between source and target specs (0.0 to 1.0).
	Similarity float64 `json:"similarity"`

	// Diff contains the computed difference between source and target specs.
	Diff *SpecDiff `json:"diff,omitempty"`

	// TransferScore is a composite score indicating transfer likelihood success.
	TransferScore float64 `json:"transfer_score"`

	// MatchReason describes why this candidate was selected.
	MatchReason string `json:"match_reason,omitempty"`
}

// CandidateRanker provides methods for ranking transfer candidates.
type CandidateRanker struct {
	// SimilarityWeight is the weight given to similarity score.
	SimilarityWeight float64

	// TacticCountWeight is the weight given to proof complexity (simpler is better).
	TacticCountWeight float64

	// DiffMagnitudeWeight is the weight given to diff magnitude.
	DiffMagnitudeWeight float64

	// SuccessRateWeight is the weight given to historical success rate.
	SuccessRateWeight float64
}

// DefaultRanker returns a ranker with default weights.
func DefaultRanker() *CandidateRanker {
	return &CandidateRanker{
		SimilarityWeight:    0.4,
		TacticCountWeight:   0.2,
		DiffMagnitudeWeight: 0.3,
		SuccessRateWeight:   0.1,
	}
}

// RankCandidates ranks candidates by their likelihood of successful transfer.
func (r *CandidateRanker) RankCandidates(candidates []*TransferCandidate, targetSpec *knowledge.SpecContent) []*TransferCandidate {
	if len(candidates) == 0 {
		return candidates
	}

	// Compute transfer scores for each candidate
	for _, c := range candidates {
		c.TransferScore = r.computeTransferScore(c, targetSpec)
	}

	// Sort by transfer score (descending)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].TransferScore > candidates[j].TransferScore
	})

	return candidates
}

// computeTransferScore calculates a composite score for a candidate.
func (r *CandidateRanker) computeTransferScore(c *TransferCandidate, targetSpec *knowledge.SpecContent) float64 {
	score := 0.0

	// Similarity component
	score += r.SimilarityWeight * c.Similarity

	// Proof complexity component (prefer simpler proofs)
	if c.ProofContent != nil && len(c.ProofContent.Tactics) > 0 {
		// Normalize: assume max useful tactics is around 20
		tacticScore := 1.0 - float64(min(len(c.ProofContent.Tactics), 20))/20.0
		score += r.TacticCountWeight * tacticScore
	}

	// Diff magnitude component
	if c.Diff == nil && c.SpecContent != nil {
		c.Diff = ComputeSpecDiff(c.SpecContent, targetSpec)
	}

	if c.Diff != nil {
		magnitudeScore := magnitudeToScore(c.Diff.Magnitude)
		score += r.DiffMagnitudeWeight * magnitudeScore
	}

	// Success rate component (if available in metadata)
	if c.ProofContent != nil && c.ProofContent.Metrics != nil {
		if successRate, ok := c.ProofContent.Metrics["success_rate"].(float64); ok {
			score += r.SuccessRateWeight * successRate
		} else {
			// Default: successful proofs have implicit 100% for this proof
			score += r.SuccessRateWeight * 1.0
		}
	}

	return score
}

// magnitudeToScore converts diff magnitude to a score (higher is better).
func magnitudeToScore(m DiffMagnitude) float64 {
	switch m {
	case DiffTrivial:
		return 1.0
	case DiffMinor:
		return 0.75
	case DiffMajor:
		return 0.4
	case DiffStructural:
		return 0.1
	default:
		return 0.0
	}
}

// FilterTransferable filters candidates to only those suitable for transfer.
func FilterTransferable(candidates []*TransferCandidate, minSimilarity float64) []*TransferCandidate {
	var filtered []*TransferCandidate

	for _, c := range candidates {
		if c.Similarity < minSimilarity {
			continue
		}

		// Skip if diff indicates structural change
		if c.Diff != nil && c.Diff.Magnitude == DiffStructural {
			continue
		}

		// Only include successful proofs
		if c.ProofContent == nil || !c.ProofContent.Success {
			continue
		}

		filtered = append(filtered, c)
	}

	return filtered
}

// BestCandidate returns the best candidate for transfer, or nil if none suitable.
func BestCandidate(candidates []*TransferCandidate, minSimilarity float64) *TransferCandidate {
	filtered := FilterTransferable(candidates, minSimilarity)
	if len(filtered) == 0 {
		return nil
	}

	// Already sorted by TransferScore
	return filtered[0]
}

// CandidatesForMagnitude returns candidates matching a specific diff magnitude.
func CandidatesForMagnitude(candidates []*TransferCandidate, magnitude DiffMagnitude) []*TransferCandidate {
	var result []*TransferCandidate

	for _, c := range candidates {
		if c.Diff != nil && c.Diff.Magnitude == magnitude {
			result = append(result, c)
		}
	}

	return result
}

// NewTransferCandidate creates a new transfer candidate from knowledge graph nodes.
func NewTransferCandidate(proofNode, specNode *knowledge.Node, similarity float64) (*TransferCandidate, error) {
	candidate := &TransferCandidate{
		ProofNode:  proofNode,
		SpecNode:   specNode,
		Similarity: similarity,
	}

	// Parse proof content
	if proofNode != nil {
		var proofContent knowledge.ProofContent
		if err := proofNode.GetContent(&proofContent); err == nil {
			candidate.ProofContent = &proofContent
		}
	}

	// Parse spec content
	if specNode != nil {
		var specContent knowledge.SpecContent
		if err := specNode.GetContent(&specContent); err == nil {
			candidate.SpecContent = &specContent
		}
	}

	return candidate, nil
}

// GetTactics returns the tactics from the proof content, or nil if not available.
func (c *TransferCandidate) GetTactics() []string {
	if c.ProofContent == nil {
		return nil
	}
	return c.ProofContent.Tactics
}

// GetLeanCode returns the Lean code from the proof content, or empty string if not available.
func (c *TransferCandidate) GetLeanCode() string {
	if c.ProofContent == nil {
		return ""
	}
	return c.ProofContent.LeanCode
}

// IsDirectlyTransferable returns true if the proof can be used directly without adaptation.
func (c *TransferCandidate) IsDirectlyTransferable() bool {
	if c.Diff == nil {
		return false
	}
	return c.Diff.Magnitude == DiffTrivial
}

// min returns the minimum of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
