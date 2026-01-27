// Package tactics provides tactic recommendation for Lean 4 proofs.
package tactics

import (
	"sort"
	"strings"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// Category represents the category of a tactic.
type Category string

const (
	// CategoryArithmetic covers numeric reasoning tactics.
	CategoryArithmetic Category = "arithmetic"
	// CategoryInduction covers inductive reasoning tactics.
	CategoryInduction Category = "induction"
	// CategorySimplification covers simplification tactics.
	CategorySimplification Category = "simplification"
	// CategoryDecision covers decision procedure tactics.
	CategoryDecision Category = "decision"
	// CategoryDefault is the fallback category.
	CategoryDefault Category = "default"
)

// Recommendation represents a recommended tactic for a proof.
type Recommendation struct {
	// Tactic is the name of the recommended Lean 4 tactic.
	Tactic string
	// Confidence is the confidence score (0.0 to 1.0).
	Confidence float64
	// Rationale explains why this tactic was recommended.
	Rationale string
	// Category is the tactic category.
	Category Category
}

// TacticProfile defines a profile of tactics for specific proof patterns.
type TacticProfile struct {
	// Name is the profile name.
	Name string
	// Tactics is the list of tactics in this profile.
	Tactics []string
	// Patterns is a list of spec patterns that match this profile.
	Patterns []string
}

// Recommender provides tactic recommendations for Lean 4 proofs.
type Recommender struct {
	graph    *knowledge.GraphStore
	profiles []TacticProfile
}

// builtInProfiles returns the default tactic profiles.
func builtInProfiles() []TacticProfile {
	return []TacticProfile{
		{
			Name:    "arithmetic",
			Tactics: []string{"omega", "simp_arith", "norm_num", "ring"},
			Patterns: []string{
				"nat", "int", "real", "add", "sub", "mul", "div",
				"sum", "product", "arithmetic", "numeric", "number",
			},
		},
		{
			Name:    "induction",
			Tactics: []string{"induction", "cases", "rcases"},
			Patterns: []string{
				"forall", "induct", "recursive", "list", "tree",
				"nat.succ", "nat.zero", "base", "step",
			},
		},
		{
			Name:    "simplification",
			Tactics: []string{"simp", "dsimp", "rfl", "trivial"},
			Patterns: []string{
				"equal", "refl", "simp", "simple", "obvious",
				"definition", "unfold", "expand",
			},
		},
		{
			Name:    "decision",
			Tactics: []string{"decide", "native_decide"},
			Patterns: []string{
				"decidable", "bool", "finite", "enum", "prop",
				"true", "false", "ite",
			},
		},
		{
			Name:    "default",
			Tactics: []string{"simp", "rfl", "trivial"},
			Patterns: []string{},
		},
	}
}

// NewRecommender creates a new tactic recommender.
// If graph is nil, recommendations are based solely on built-in profiles.
func NewRecommender(graph *knowledge.GraphStore) *Recommender {
	return &Recommender{
		graph:    graph,
		profiles: builtInProfiles(),
	}
}

// Recommend returns tactic recommendations for a given spec.
// The complexity parameter (1-10) influences the recommendation strategy:
// - Low complexity (1-3): prefer simple tactics
// - Medium complexity (4-6): balanced approach
// - High complexity (7-10): prefer powerful tactics
func (r *Recommender) Recommend(specContent *knowledge.SpecContent, complexity int) []Recommendation {
	// Clamp complexity to valid range
	if complexity < 1 {
		complexity = 1
	}
	if complexity > 10 {
		complexity = 10
	}

	var recommendations []Recommendation

	// First, check the knowledge graph for similar successful proofs
	if r.graph != nil {
		graphRecs := r.recommendFromGraph(specContent, complexity)
		recommendations = append(recommendations, graphRecs...)
	}

	// Then, match spec patterns to profiles
	profileRecs := r.recommendFromProfiles(specContent, complexity)
	recommendations = append(recommendations, profileRecs...)

	// Deduplicate and sort by confidence
	recommendations = r.deduplicateAndSort(recommendations)

	return recommendations
}

// recommendFromGraph queries the knowledge graph for similar successful proofs
// and extracts their tactics as recommendations.
func (r *Recommender) recommendFromGraph(specContent *knowledge.SpecContent, complexity int) []Recommendation {
	var recommendations []Recommendation

	query := knowledge.NewQuery(r.graph)

	// Find proofs for similar specs
	proofResults := query.FindProofsForSpec(specContent, 10)

	for _, result := range proofResults {
		var proofContent knowledge.ProofContent
		if err := result.Node.GetContent(&proofContent); err != nil {
			continue
		}

		if !proofContent.Success {
			continue
		}

		// Extract tactics from successful proofs
		for i, tactic := range proofContent.Tactics {
			// Weight earlier tactics slightly higher
			positionWeight := 1.0 - (float64(i) * 0.05)
			if positionWeight < 0.5 {
				positionWeight = 0.5
			}

			confidence := result.Score * positionWeight
			if confidence > 1.0 {
				confidence = 1.0
			}

			category := r.categorizeTactic(tactic)
			recommendations = append(recommendations, Recommendation{
				Tactic:     tactic,
				Confidence: confidence,
				Rationale:  "Used in similar successful proof: " + result.MatchReason,
				Category:   category,
			})
		}
	}

	return recommendations
}

// recommendFromProfiles matches spec content against built-in profiles.
func (r *Recommender) recommendFromProfiles(specContent *knowledge.SpecContent, complexity int) []Recommendation {
	var recommendations []Recommendation

	// Extract searchable text from spec
	searchText := r.extractSearchText(specContent)

	// Score each profile
	type profileScore struct {
		profile TacticProfile
		score   float64
	}
	var scoredProfiles []profileScore

	for _, profile := range r.profiles {
		score := r.matchProfile(searchText, profile)
		if score > 0 || profile.Name == "default" {
			scoredProfiles = append(scoredProfiles, profileScore{
				profile: profile,
				score:   score,
			})
		}
	}

	// Sort profiles by score
	sort.Slice(scoredProfiles, func(i, j int) bool {
		return scoredProfiles[i].score > scoredProfiles[j].score
	})

	// Generate recommendations from top profiles
	for _, sp := range scoredProfiles {
		category := profileNameToCategory(sp.profile.Name)

		// Adjust confidence based on complexity
		baseConfidence := sp.score
		if sp.score == 0 && sp.profile.Name == "default" {
			baseConfidence = 0.3 // Default profile gets low base confidence
		}

		for i, tactic := range sp.profile.Tactics {
			// Weight tactics within profile
			tacticWeight := r.tacticWeightForComplexity(tactic, complexity)
			positionWeight := 1.0 - (float64(i) * 0.1)
			if positionWeight < 0.5 {
				positionWeight = 0.5
			}

			confidence := baseConfidence * tacticWeight * positionWeight
			if confidence > 0.95 {
				confidence = 0.95 // Cap profile-based recommendations
			}

			rationale := "Matches " + sp.profile.Name + " profile"
			if sp.profile.Name == "default" {
				rationale = "Default tactic for general proofs"
			}

			recommendations = append(recommendations, Recommendation{
				Tactic:     tactic,
				Confidence: confidence,
				Rationale:  rationale,
				Category:   category,
			})
		}
	}

	return recommendations
}

// extractSearchText creates a searchable string from spec content.
func (r *Recommender) extractSearchText(spec *knowledge.SpecContent) string {
	var parts []string

	if spec.State != "" {
		parts = append(parts, strings.ToLower(spec.State))
	}
	if len(spec.Inv) > 0 {
		parts = append(parts, strings.ToLower(string(spec.Inv)))
	}
	if len(spec.Goal) > 0 {
		parts = append(parts, strings.ToLower(string(spec.Goal)))
	}
	if len(spec.Step) > 0 {
		parts = append(parts, strings.ToLower(string(spec.Step)))
	}
	if len(spec.Metric) > 0 {
		parts = append(parts, strings.ToLower(string(spec.Metric)))
	}

	return strings.Join(parts, " ")
}

// matchProfile computes a match score between search text and a profile.
func (r *Recommender) matchProfile(searchText string, profile TacticProfile) float64 {
	if len(profile.Patterns) == 0 {
		return 0
	}

	matches := 0
	for _, pattern := range profile.Patterns {
		if strings.Contains(searchText, pattern) {
			matches++
		}
	}

	if matches == 0 {
		return 0
	}

	// Score based on proportion of patterns matched
	return float64(matches) / float64(len(profile.Patterns))
}

// tacticWeightForComplexity adjusts tactic weight based on complexity.
func (r *Recommender) tacticWeightForComplexity(tactic string, complexity int) float64 {
	// Simple tactics are preferred for low complexity
	simpleTactics := map[string]bool{
		"rfl": true, "trivial": true, "simp": true, "decide": true,
	}

	// Powerful tactics are preferred for high complexity
	powerfulTactics := map[string]bool{
		"omega": true, "ring": true, "induction": true, "rcases": true,
	}

	if complexity <= 3 {
		if simpleTactics[tactic] {
			return 1.2
		}
		if powerfulTactics[tactic] {
			return 0.7
		}
	} else if complexity >= 7 {
		if powerfulTactics[tactic] {
			return 1.2
		}
		if simpleTactics[tactic] {
			return 0.8
		}
	}

	return 1.0
}

// categorizeTactic determines the category of a tactic.
func (r *Recommender) categorizeTactic(tactic string) Category {
	tacticLower := strings.ToLower(tactic)

	// Check arithmetic tactics
	arithmeticTactics := []string{"omega", "simp_arith", "norm_num", "ring", "linarith", "nlinarith"}
	for _, t := range arithmeticTactics {
		if strings.HasPrefix(tacticLower, t) {
			return CategoryArithmetic
		}
	}

	// Check induction tactics
	inductionTactics := []string{"induction", "cases", "rcases", "match"}
	for _, t := range inductionTactics {
		if strings.HasPrefix(tacticLower, t) {
			return CategoryInduction
		}
	}

	// Check simplification tactics
	simpTactics := []string{"simp", "dsimp", "rfl", "trivial", "exact", "apply"}
	for _, t := range simpTactics {
		if strings.HasPrefix(tacticLower, t) {
			return CategorySimplification
		}
	}

	// Check decision tactics
	decisionTactics := []string{"decide", "native_decide", "norm_cast"}
	for _, t := range decisionTactics {
		if strings.HasPrefix(tacticLower, t) {
			return CategoryDecision
		}
	}

	return CategoryDefault
}

// profileNameToCategory converts a profile name to a Category.
func profileNameToCategory(name string) Category {
	switch name {
	case "arithmetic":
		return CategoryArithmetic
	case "induction":
		return CategoryInduction
	case "simplification":
		return CategorySimplification
	case "decision":
		return CategoryDecision
	default:
		return CategoryDefault
	}
}

// deduplicateAndSort removes duplicate tactics and sorts by confidence.
func (r *Recommender) deduplicateAndSort(recs []Recommendation) []Recommendation {
	// Keep the highest confidence recommendation for each tactic
	tacticBest := make(map[string]Recommendation)

	for _, rec := range recs {
		existing, found := tacticBest[rec.Tactic]
		if !found || rec.Confidence > existing.Confidence {
			tacticBest[rec.Tactic] = rec
		}
	}

	// Convert back to slice
	result := make([]Recommendation, 0, len(tacticBest))
	for _, rec := range tacticBest {
		result = append(result, rec)
	}

	// Sort by confidence descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].Confidence > result[j].Confidence
	})

	return result
}
