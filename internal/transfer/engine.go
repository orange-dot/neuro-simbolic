// Package transfer provides proof transfer capabilities for adapting proofs between similar specifications.
package transfer

import (
	"fmt"
	"strings"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// ProofTransferEngine handles proof adaptation between similar specifications.
type ProofTransferEngine struct {
	// KnowledgeGraph is the underlying knowledge graph store.
	KnowledgeGraph *knowledge.GraphStore

	// Query provides query capabilities for the knowledge graph.
	Query *knowledge.Query

	// Threshold is the minimum similarity score for transfer attempts.
	Threshold float64

	// Ranker is used to rank transfer candidates.
	Ranker *CandidateRanker

	// MaxCandidates is the maximum number of candidates to consider.
	MaxCandidates int
}

// TransferResult contains the outcome of a proof transfer attempt.
type TransferResult struct {
	// Success indicates whether the transfer was successful.
	Success bool `json:"success"`

	// SourceProofID is the ID of the source proof node.
	SourceProofID string `json:"source_proof_id"`

	// SourceSpecID is the ID of the source spec node.
	SourceSpecID string `json:"source_spec_id"`

	// Similarity is the similarity score between source and target specs.
	Similarity float64 `json:"similarity"`

	// AdaptedTactics contains the adapted tactics for the target spec.
	AdaptedTactics []string `json:"adapted_tactics"`

	// Diff contains the computed difference between specs.
	Diff *SpecDiff `json:"diff,omitempty"`

	// TransferApproach describes how the transfer was performed.
	TransferApproach string `json:"transfer_approach"`

	// Confidence is the estimated confidence in the transfer (0.0 to 1.0).
	Confidence float64 `json:"confidence"`

	// Warnings contains any warnings about the transfer.
	Warnings []string `json:"warnings,omitempty"`

	// AdaptedLeanCode contains adapted Lean code if available.
	AdaptedLeanCode string `json:"adapted_lean_code,omitempty"`
}

// EngineConfig holds configuration for the proof transfer engine.
type EngineConfig struct {
	// Threshold is the minimum similarity for transfer attempts (default: 0.7).
	Threshold float64

	// MaxCandidates is the maximum candidates to consider (default: 10).
	MaxCandidates int

	// Ranker is a custom candidate ranker (optional).
	Ranker *CandidateRanker
}

// NewProofTransferEngine creates a new proof transfer engine.
func NewProofTransferEngine(graph *knowledge.GraphStore, threshold float64) *ProofTransferEngine {
	if threshold <= 0 {
		threshold = 0.7
	}

	engine := &ProofTransferEngine{
		KnowledgeGraph: graph,
		Threshold:      threshold,
		Ranker:         DefaultRanker(),
		MaxCandidates:  10,
	}

	if graph != nil {
		engine.Query = knowledge.NewQuery(graph)
	}

	return engine
}

// NewProofTransferEngineWithConfig creates a new engine with full configuration.
func NewProofTransferEngineWithConfig(graph *knowledge.GraphStore, cfg EngineConfig) *ProofTransferEngine {
	threshold := cfg.Threshold
	if threshold <= 0 {
		threshold = 0.7
	}

	maxCandidates := cfg.MaxCandidates
	if maxCandidates <= 0 {
		maxCandidates = 10
	}

	ranker := cfg.Ranker
	if ranker == nil {
		ranker = DefaultRanker()
	}

	engine := &ProofTransferEngine{
		KnowledgeGraph: graph,
		Threshold:      threshold,
		Ranker:         ranker,
		MaxCandidates:  maxCandidates,
	}

	if graph != nil {
		engine.Query = knowledge.NewQuery(graph)
	}

	return engine
}

// FindTransferableProof finds the best proof that can be transferred to the target spec.
func (e *ProofTransferEngine) FindTransferableProof(targetSpec *knowledge.SpecContent) (*TransferCandidate, error) {
	if e.Query == nil {
		return nil, fmt.Errorf("no knowledge graph configured")
	}

	if targetSpec == nil {
		return nil, fmt.Errorf("target spec is nil")
	}

	// Find proofs for similar specs
	results := e.Query.FindProofsForSpec(targetSpec, e.MaxCandidates)
	if len(results) == 0 {
		return nil, nil // No candidates found, not an error
	}

	// Convert to transfer candidates
	candidates := make([]*TransferCandidate, 0, len(results))
	for _, result := range results {
		if result.Score < e.Threshold {
			continue
		}

		// Get the spec node that this proof proves
		specNode := e.findSpecForProof(result.Node)

		candidate, err := NewTransferCandidate(result.Node, specNode, result.Score)
		if err != nil {
			continue
		}

		candidate.MatchReason = result.MatchReason

		// Compute diff if we have spec content
		if candidate.SpecContent != nil {
			candidate.Diff = ComputeSpecDiff(candidate.SpecContent, targetSpec)
		}

		candidates = append(candidates, candidate)
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// Rank candidates
	candidates = e.Ranker.RankCandidates(candidates, targetSpec)

	// Filter to transferable candidates
	candidates = FilterTransferable(candidates, e.Threshold)

	if len(candidates) == 0 {
		return nil, nil
	}

	return candidates[0], nil
}

// findSpecForProof finds the spec node that a proof proves.
func (e *ProofTransferEngine) findSpecForProof(proofNode *knowledge.Node) *knowledge.Node {
	if proofNode == nil || e.KnowledgeGraph == nil {
		return nil
	}

	edges := e.KnowledgeGraph.GetOutgoingEdges(proofNode.ID)
	for _, edge := range edges {
		if edge.Type == knowledge.EdgeProves {
			return e.KnowledgeGraph.GetNode(edge.ToID)
		}
	}

	return nil
}

// AdaptProof adapts a source proof for a target specification.
func (e *ProofTransferEngine) AdaptProof(source *TransferCandidate, targetSpec *knowledge.SpecContent) (*TransferResult, error) {
	if source == nil {
		return nil, fmt.Errorf("source candidate is nil")
	}

	if targetSpec == nil {
		return nil, fmt.Errorf("target spec is nil")
	}

	// Ensure we have a diff
	diff := source.Diff
	if diff == nil {
		diff = ComputeSpecDiff(source.SpecContent, targetSpec)
	}

	result := &TransferResult{
		SourceProofID: "",
		SourceSpecID:  "",
		Similarity:    source.Similarity,
		Diff:          diff,
	}

	if source.ProofNode != nil {
		result.SourceProofID = source.ProofNode.ID
	}
	if source.SpecNode != nil {
		result.SourceSpecID = source.SpecNode.ID
	}

	// Get source tactics
	sourceTactics := source.GetTactics()
	if len(sourceTactics) == 0 {
		result.Success = false
		result.Warnings = append(result.Warnings, "source proof has no tactics")
		return result, nil
	}

	// Adapt tactics based on diff magnitude
	switch diff.Magnitude {
	case DiffTrivial:
		result.AdaptedTactics = e.adaptTrivial(sourceTactics, diff)
		result.TransferApproach = "direct_transfer"
		result.Confidence = 0.95
		result.Success = true

	case DiffMinor:
		result.AdaptedTactics = e.adaptMinor(sourceTactics, diff, source, targetSpec)
		result.TransferApproach = "adapt_tactics"
		result.Confidence = 0.75
		result.Success = true

	case DiffMajor:
		result.AdaptedTactics = e.adaptMajor(sourceTactics, diff, source, targetSpec)
		result.TransferApproach = "tactics_as_hints"
		result.Confidence = 0.4
		result.Success = true
		result.Warnings = append(result.Warnings, "major changes detected, tactics are hints only")

	case DiffStructural:
		result.TransferApproach = "new_proof_required"
		result.Confidence = 0.0
		result.Success = false
		result.Warnings = append(result.Warnings, "structural changes require new proof")
		// Still provide original tactics as reference
		result.AdaptedTactics = sourceTactics
	}

	// Adapt Lean code if available
	if source.GetLeanCode() != "" {
		result.AdaptedLeanCode = e.adaptLeanCode(source.GetLeanCode(), diff, source, targetSpec)
	}

	return result, nil
}

// adaptTrivial handles trivial changes (constants only).
func (e *ProofTransferEngine) adaptTrivial(tactics []string, diff *SpecDiff) []string {
	// For trivial changes, tactics can often be used directly
	return copyTactics(tactics)
}

// adaptMinor handles minor changes (small expression changes).
func (e *ProofTransferEngine) adaptMinor(tactics []string, diff *SpecDiff, source *TransferCandidate, targetSpec *knowledge.SpecContent) []string {
	adapted := make([]string, 0, len(tactics))

	for _, tactic := range tactics {
		adaptedTactic := tactic

		// If goal changed, adjust goal-related tactics
		if diff.GoalChanged {
			adaptedTactic = e.adjustTacticForGoalChange(adaptedTactic, diff)
		}

		// If invariant changed, adjust invariant-related tactics
		if diff.InvChanged {
			adaptedTactic = e.adjustTacticForInvChange(adaptedTactic, diff)
		}

		// If step changed, adjust step-related tactics
		if diff.StepChanged {
			adaptedTactic = e.adjustTacticForStepChange(adaptedTactic, diff)
		}

		adapted = append(adapted, adaptedTactic)
	}

	// Add retry variants for robustness
	adapted = e.addRetryVariants(adapted)

	return adapted
}

// adaptMajor handles major changes (significant expression changes).
func (e *ProofTransferEngine) adaptMajor(tactics []string, diff *SpecDiff, source *TransferCandidate, targetSpec *knowledge.SpecContent) []string {
	// For major changes, provide tactics as hints with more alternatives
	adapted := make([]string, 0, len(tactics)*2)

	// Add original tactics
	for _, tactic := range tactics {
		adapted = append(adapted, tactic)
	}

	// Add generic fallback tactics
	genericTactics := e.getGenericTactics(diff)
	adapted = append(adapted, genericTactics...)

	// Add exploratory tactics
	adapted = append(adapted, "try { simp [*] }")
	adapted = append(adapted, "try { omega }")
	adapted = append(adapted, "try { decide }")
	adapted = append(adapted, "try { ring }")

	return adapted
}

// adjustTacticForGoalChange modifies a tactic based on goal changes.
func (e *ProofTransferEngine) adjustTacticForGoalChange(tactic string, diff *SpecDiff) string {
	// If the goal similarity is high, tactic likely still applies
	if fd, ok := diff.FieldDiffs["goal"]; ok && fd.Similarity > 0.8 {
		return tactic
	}

	// Wrap in try block for safety
	if !strings.HasPrefix(tactic, "try") && !strings.HasPrefix(tactic, "--") {
		return fmt.Sprintf("try { %s }", tactic)
	}

	return tactic
}

// adjustTacticForInvChange modifies a tactic based on invariant changes.
func (e *ProofTransferEngine) adjustTacticForInvChange(tactic string, diff *SpecDiff) string {
	// Similar logic as goal changes
	if fd, ok := diff.FieldDiffs["inv"]; ok && fd.Similarity > 0.8 {
		return tactic
	}

	if !strings.HasPrefix(tactic, "try") && !strings.HasPrefix(tactic, "--") {
		return fmt.Sprintf("try { %s }", tactic)
	}

	return tactic
}

// adjustTacticForStepChange modifies a tactic based on step function changes.
func (e *ProofTransferEngine) adjustTacticForStepChange(tactic string, diff *SpecDiff) string {
	// Step changes often require more careful handling
	if strings.Contains(tactic, "unfold") || strings.Contains(tactic, "step") {
		// Likely needs adjustment
		return fmt.Sprintf("try { %s }", tactic)
	}

	return tactic
}

// addRetryVariants adds retry variants for robustness.
func (e *ProofTransferEngine) addRetryVariants(tactics []string) []string {
	result := make([]string, 0, len(tactics)+3)

	// Add original tactics
	result = append(result, tactics...)

	// Add some general recovery tactics at the end
	result = append(result, "try { assumption }")
	result = append(result, "try { trivial }")

	return result
}

// getGenericTactics returns generic tactics based on the type of changes.
func (e *ProofTransferEngine) getGenericTactics(diff *SpecDiff) []string {
	tactics := []string{}

	// Add tactics based on what changed
	if diff.GoalChanged {
		tactics = append(tactics, "-- Goal changed, consider these:")
		tactics = append(tactics, "try { exact?; done }")
	}

	if diff.InvChanged {
		tactics = append(tactics, "-- Invariant changed, consider these:")
		tactics = append(tactics, "try { simp [*]; done }")
	}

	if diff.StepChanged {
		tactics = append(tactics, "-- Step function changed, consider these:")
		tactics = append(tactics, "try { unfold_projs; simp; done }")
	}

	if diff.MetricChanged {
		tactics = append(tactics, "-- Metric changed, consider these:")
		tactics = append(tactics, "try { omega; done }")
	}

	return tactics
}

// adaptLeanCode adapts Lean proof code for the target spec.
func (e *ProofTransferEngine) adaptLeanCode(code string, diff *SpecDiff, source *TransferCandidate, targetSpec *knowledge.SpecContent) string {
	if code == "" {
		return ""
	}

	// For trivial changes, return as-is with a comment
	if diff.Magnitude == DiffTrivial {
		return fmt.Sprintf("-- Adapted from proof of %s (trivial transfer)\n%s",
			source.SpecNode.Name, code)
	}

	// For other changes, add warning comments
	adapted := fmt.Sprintf("-- Adapted from proof of %s (%s transfer, may need adjustment)\n",
		source.SpecNode.Name, diff.Magnitude)

	if len(diff.ChangedFields) > 0 {
		adapted += fmt.Sprintf("-- Changed fields: %s\n", strings.Join(diff.ChangedFields, ", "))
	}

	adapted += code

	return adapted
}

// Transfer performs the full transfer operation: find candidate and adapt.
func (e *ProofTransferEngine) Transfer(targetSpec *knowledge.SpecContent) (*TransferResult, error) {
	// Find best candidate
	candidate, err := e.FindTransferableProof(targetSpec)
	if err != nil {
		return nil, fmt.Errorf("finding transferable proof: %w", err)
	}

	if candidate == nil {
		return &TransferResult{
			Success:          false,
			TransferApproach: "no_candidate_found",
			Warnings:         []string{"no suitable proof found for transfer"},
		}, nil
	}

	// Adapt the proof
	return e.AdaptProof(candidate, targetSpec)
}

// SetThreshold updates the similarity threshold.
func (e *ProofTransferEngine) SetThreshold(threshold float64) {
	if threshold > 0 && threshold <= 1.0 {
		e.Threshold = threshold
	}
}

// SetMaxCandidates updates the maximum number of candidates to consider.
func (e *ProofTransferEngine) SetMaxCandidates(max int) {
	if max > 0 {
		e.MaxCandidates = max
	}
}

// copyTactics creates a copy of a tactics slice.
func copyTactics(tactics []string) []string {
	if tactics == nil {
		return nil
	}
	result := make([]string, len(tactics))
	copy(result, tactics)
	return result
}
