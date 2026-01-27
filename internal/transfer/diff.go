// Package transfer provides proof transfer capabilities for adapting proofs between similar specifications.
package transfer

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// DiffMagnitude represents the magnitude of changes between two specs.
type DiffMagnitude string

const (
	// DiffTrivial indicates only constant changes (e.g., numeric literals).
	DiffTrivial DiffMagnitude = "trivial"
	// DiffMinor indicates small expression changes that preserve structure.
	DiffMinor DiffMagnitude = "minor"
	// DiffMajor indicates significant changes to expressions or logic.
	DiffMajor DiffMagnitude = "major"
	// DiffStructural indicates a complete restructure requiring new proof approach.
	DiffStructural DiffMagnitude = "structural"
)

// SpecDiff represents the differences between two specifications.
type SpecDiff struct {
	// StateChanged indicates if the state type changed.
	StateChanged bool `json:"state_changed"`

	// InvChanged indicates if the invariant changed.
	InvChanged bool `json:"inv_changed"`

	// GoalChanged indicates if the goal changed.
	GoalChanged bool `json:"goal_changed"`

	// StepChanged indicates if the step function changed.
	StepChanged bool `json:"step_changed"`

	// MetricChanged indicates if the metric changed.
	MetricChanged bool `json:"metric_changed"`

	// ChangedFields lists the names of fields that changed.
	ChangedFields []string `json:"changed_fields"`

	// Magnitude indicates the overall magnitude of changes.
	Magnitude DiffMagnitude `json:"magnitude"`

	// OldSpec is the original specification.
	OldSpec *knowledge.SpecContent `json:"old_spec,omitempty"`

	// NewSpec is the new specification.
	NewSpec *knowledge.SpecContent `json:"new_spec,omitempty"`

	// FieldDiffs contains detailed diffs for each changed field.
	FieldDiffs map[string]*FieldDiff `json:"field_diffs,omitempty"`
}

// FieldDiff contains detailed information about a single field change.
type FieldDiff struct {
	// FieldName is the name of the changed field.
	FieldName string `json:"field_name"`

	// OldValue is the original value (JSON).
	OldValue json.RawMessage `json:"old_value,omitempty"`

	// NewValue is the new value (JSON).
	NewValue json.RawMessage `json:"new_value,omitempty"`

	// TokensAdded is the count of tokens added.
	TokensAdded int `json:"tokens_added"`

	// TokensRemoved is the count of tokens removed.
	TokensRemoved int `json:"tokens_removed"`

	// Similarity is the structural similarity (0.0 to 1.0).
	Similarity float64 `json:"similarity"`
}

// ComputeSpecDiff computes the difference between two specifications.
func ComputeSpecDiff(old, new *knowledge.SpecContent) *SpecDiff {
	if old == nil || new == nil {
		return &SpecDiff{
			Magnitude: DiffStructural,
		}
	}

	diff := &SpecDiff{
		OldSpec:    old,
		NewSpec:    new,
		FieldDiffs: make(map[string]*FieldDiff),
	}

	// Check state type
	if old.State != new.State {
		diff.StateChanged = true
		diff.ChangedFields = append(diff.ChangedFields, "state")
		diff.FieldDiffs["state"] = &FieldDiff{
			FieldName:  "state",
			Similarity: stringSimilarity(old.State, new.State),
		}
	}

	// Check invariant
	if !bytes.Equal(old.Inv, new.Inv) {
		diff.InvChanged = true
		diff.ChangedFields = append(diff.ChangedFields, "inv")
		diff.FieldDiffs["inv"] = computeFieldDiff("inv", old.Inv, new.Inv)
	}

	// Check goal
	if !bytes.Equal(old.Goal, new.Goal) {
		diff.GoalChanged = true
		diff.ChangedFields = append(diff.ChangedFields, "goal")
		diff.FieldDiffs["goal"] = computeFieldDiff("goal", old.Goal, new.Goal)
	}

	// Check step
	if !bytes.Equal(old.Step, new.Step) {
		diff.StepChanged = true
		diff.ChangedFields = append(diff.ChangedFields, "step")
		diff.FieldDiffs["step"] = computeFieldDiff("step", old.Step, new.Step)
	}

	// Check metric
	if !bytes.Equal(old.Metric, new.Metric) {
		diff.MetricChanged = true
		diff.ChangedFields = append(diff.ChangedFields, "metric")
		diff.FieldDiffs["metric"] = computeFieldDiff("metric", old.Metric, new.Metric)
	}

	// Compute overall magnitude
	diff.Magnitude = computeMagnitude(diff)

	return diff
}

// computeFieldDiff computes detailed diff for a single JSON field.
func computeFieldDiff(name string, oldVal, newVal json.RawMessage) *FieldDiff {
	fd := &FieldDiff{
		FieldName: name,
		OldValue:  oldVal,
		NewValue:  newVal,
	}

	oldTokens := tokenize(string(oldVal))
	newTokens := tokenize(string(newVal))

	// Build token sets
	oldSet := make(map[string]int)
	for _, t := range oldTokens {
		oldSet[t]++
	}

	newSet := make(map[string]int)
	for _, t := range newTokens {
		newSet[t]++
	}

	// Count additions and removals
	for t, count := range newSet {
		if oldCount, exists := oldSet[t]; exists {
			if count > oldCount {
				fd.TokensAdded += count - oldCount
			}
		} else {
			fd.TokensAdded += count
		}
	}

	for t, count := range oldSet {
		if newCount, exists := newSet[t]; exists {
			if count > newCount {
				fd.TokensRemoved += count - newCount
			}
		} else {
			fd.TokensRemoved += count
		}
	}

	// Compute similarity using Jaccard index
	fd.Similarity = jsonSimilarity(oldVal, newVal)

	return fd
}

// computeMagnitude determines the overall diff magnitude.
func computeMagnitude(diff *SpecDiff) DiffMagnitude {
	// State type change is always structural
	if diff.StateChanged {
		return DiffStructural
	}

	// No changes
	if len(diff.ChangedFields) == 0 {
		return DiffTrivial
	}

	// Calculate average similarity of changed fields
	var totalSim float64
	var count int
	for _, fd := range diff.FieldDiffs {
		totalSim += fd.Similarity
		count++
	}

	avgSim := totalSim / float64(count)

	// Count significant changes (inv, goal, step are more important)
	significantChanges := 0
	if diff.InvChanged {
		significantChanges++
	}
	if diff.GoalChanged {
		significantChanges++
	}
	if diff.StepChanged {
		significantChanges++
	}

	// Determine magnitude based on similarity and number of changes
	switch {
	case avgSim >= 0.9 && significantChanges <= 1:
		return DiffTrivial
	case avgSim >= 0.7 && significantChanges <= 2:
		return DiffMinor
	case avgSim >= 0.4:
		return DiffMajor
	default:
		return DiffStructural
	}
}

// tokenize splits a string into tokens for comparison.
func tokenize(s string) []string {
	var tokens []string
	var current strings.Builder

	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			current.WriteRune(c)
		} else if current.Len() > 0 {
			tokens = append(tokens, strings.ToLower(current.String()))
			current.Reset()
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, strings.ToLower(current.String()))
	}

	return tokens
}

// jsonSimilarity computes Jaccard similarity between two JSON values.
func jsonSimilarity(a, b []byte) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	// Exact match
	if bytes.Equal(a, b) {
		return 1.0
	}

	tokensA := tokenize(string(a))
	tokensB := tokenize(string(b))

	if len(tokensA) == 0 && len(tokensB) == 0 {
		return 1.0
	}
	if len(tokensA) == 0 || len(tokensB) == 0 {
		return 0.0
	}

	// Jaccard similarity
	setA := make(map[string]bool)
	for _, t := range tokensA {
		setA[t] = true
	}

	intersection := 0
	for _, t := range tokensB {
		if setA[t] {
			intersection++
			delete(setA, t) // Count each match only once
		}
	}

	// Rebuild setA for union calculation
	setA = make(map[string]bool)
	for _, t := range tokensA {
		setA[t] = true
	}
	for _, t := range tokensB {
		setA[t] = true
	}
	union := len(setA)

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// stringSimilarity computes simple similarity between two strings.
func stringSimilarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	if a == "" || b == "" {
		return 0.0
	}

	// Simple character-level Jaccard
	setA := make(map[rune]bool)
	for _, c := range strings.ToLower(a) {
		setA[c] = true
	}

	setB := make(map[rune]bool)
	for _, c := range strings.ToLower(b) {
		setB[c] = true
	}

	intersection := 0
	for c := range setA {
		if setB[c] {
			intersection++
		}
	}

	union := len(setA) + len(setB) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// IsTransferable returns true if the diff magnitude allows proof transfer.
func (d *SpecDiff) IsTransferable() bool {
	return d.Magnitude == DiffTrivial || d.Magnitude == DiffMinor
}

// RequiresAdaptation returns true if tactics need modification.
func (d *SpecDiff) RequiresAdaptation() bool {
	return d.Magnitude != DiffTrivial && len(d.ChangedFields) > 0
}

// SuggestedApproach returns a recommendation for how to handle the transfer.
func (d *SpecDiff) SuggestedApproach() string {
	switch d.Magnitude {
	case DiffTrivial:
		return "direct_transfer"
	case DiffMinor:
		return "adapt_tactics"
	case DiffMajor:
		return "tactics_as_hints"
	case DiffStructural:
		return "new_proof_required"
	default:
		return "unknown"
	}
}
