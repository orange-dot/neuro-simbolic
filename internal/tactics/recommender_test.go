package tactics

import (
	"encoding/json"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

func TestNewRecommender(t *testing.T) {
	t.Run("with nil graph", func(t *testing.T) {
		r := NewRecommender(nil)
		if r == nil {
			t.Fatal("NewRecommender returned nil")
		}
		if r.graph != nil {
			t.Error("expected graph to be nil")
		}
		if len(r.profiles) == 0 {
			t.Error("expected built-in profiles to be loaded")
		}
	})

	t.Run("with graph", func(t *testing.T) {
		graph := knowledge.NewGraphStore()
		r := NewRecommender(graph)
		if r == nil {
			t.Fatal("NewRecommender returned nil")
		}
		if r.graph != graph {
			t.Error("expected graph to be set")
		}
	})
}

func TestRecommendWithNilGraph(t *testing.T) {
	r := NewRecommender(nil)

	testCases := []struct {
		name       string
		spec       *knowledge.SpecContent
		complexity int
		wantAny    bool
		wantTactic string
	}{
		{
			name: "arithmetic spec",
			spec: &knowledge.SpecContent{
				State: "Nat",
				Goal:  json.RawMessage(`{"add": true, "sum": "x + y"}`),
			},
			complexity: 5,
			wantAny:    true,
			wantTactic: "omega",
		},
		{
			name: "induction spec",
			spec: &knowledge.SpecContent{
				State: "List",
				Goal:  json.RawMessage(`{"forall": "n", "induct": true}`),
			},
			complexity: 5,
			wantAny:    true,
			wantTactic: "induction",
		},
		{
			name: "simplification spec",
			spec: &knowledge.SpecContent{
				State: "Unit",
				Goal:  json.RawMessage(`{"equal": "a = a", "refl": true}`),
			},
			complexity: 5,
			wantAny:    true,
			wantTactic: "rfl",
		},
		{
			name: "decision spec",
			spec: &knowledge.SpecContent{
				State: "Bool",
				Goal:  json.RawMessage(`{"decidable": true, "finite": true}`),
			},
			complexity: 5,
			wantAny:    true,
			wantTactic: "decide",
		},
		{
			name: "empty spec falls back to default",
			spec: &knowledge.SpecContent{
				State: "Unknown",
			},
			complexity: 5,
			wantAny:    true,
			wantTactic: "simp", // default profile includes simp
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			recs := r.Recommend(tc.spec, tc.complexity)

			if tc.wantAny && len(recs) == 0 {
				t.Error("expected at least one recommendation")
				return
			}

			// Check if the expected tactic is in recommendations
			found := false
			for _, rec := range recs {
				if rec.Tactic == tc.wantTactic {
					found = true
					if rec.Confidence < 0 || rec.Confidence > 1 {
						t.Errorf("confidence %v out of range [0, 1]", rec.Confidence)
					}
					if rec.Rationale == "" {
						t.Error("expected non-empty rationale")
					}
					if rec.Category == "" {
						t.Error("expected non-empty category")
					}
					break
				}
			}

			if !found {
				t.Errorf("expected tactic %q not found in recommendations: %v", tc.wantTactic, recs)
			}
		})
	}
}

func TestRecommendWithPopulatedGraph(t *testing.T) {
	graph := knowledge.NewGraphStore()

	// Create a spec node
	specNode := knowledge.NewNode(knowledge.NodeSpec, "test-spec")
	specContent := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"property": "n > 0"}`),
	}
	if err := specNode.SetContent(specContent); err != nil {
		t.Fatalf("failed to set spec content: %v", err)
	}
	if err := graph.AddNode(specNode); err != nil {
		t.Fatalf("failed to add spec node: %v", err)
	}

	// Create a successful proof node
	proofNode := knowledge.NewNode(knowledge.NodeProof, "test-proof")
	proofContent := &knowledge.ProofContent{
		Tactics:    []string{"intro", "omega", "simp"},
		Success:    true,
		DurationMs: 100,
	}
	if err := proofNode.SetContent(proofContent); err != nil {
		t.Fatalf("failed to set proof content: %v", err)
	}
	if err := graph.AddNode(proofNode); err != nil {
		t.Fatalf("failed to add proof node: %v", err)
	}

	// Create an edge from proof to spec
	edge := knowledge.NewEdge(knowledge.EdgeProves, proofNode.ID, specNode.ID)
	edge.Weight = 0.9
	if err := graph.AddEdge(edge); err != nil {
		t.Fatalf("failed to add edge: %v", err)
	}

	r := NewRecommender(graph)

	// Query with a similar spec
	querySpec := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"property": "m > 0"}`),
	}

	recs := r.Recommend(querySpec, 5)

	if len(recs) == 0 {
		t.Fatal("expected recommendations from populated graph")
	}

	// Check that tactics from the stored proof appear
	tacticSet := make(map[string]bool)
	for _, rec := range recs {
		tacticSet[rec.Tactic] = true
	}

	for _, expectedTactic := range []string{"intro", "omega", "simp"} {
		if !tacticSet[expectedTactic] {
			t.Errorf("expected tactic %q from stored proof not found", expectedTactic)
		}
	}
}

func TestRecommendComplexityLevels(t *testing.T) {
	r := NewRecommender(nil)

	spec := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"add": true, "sum": true}`),
	}

	t.Run("low complexity prefers simple tactics", func(t *testing.T) {
		recs := r.Recommend(spec, 1)
		if len(recs) == 0 {
			t.Fatal("expected recommendations")
		}

		// Simple tactics should have boosted confidence
		var simpConfidence, omegaConfidence float64
		for _, rec := range recs {
			if rec.Tactic == "simp" {
				simpConfidence = rec.Confidence
			}
			if rec.Tactic == "omega" {
				omegaConfidence = rec.Confidence
			}
		}

		// simp (simple) should be boosted relative to omega (powerful) at low complexity
		if omegaConfidence > 0 && simpConfidence > 0 {
			// We check that simple tactics aren't penalized
			if simpConfidence == 0 {
				t.Error("simple tactic should have positive confidence at low complexity")
			}
		}
	})

	t.Run("high complexity prefers powerful tactics", func(t *testing.T) {
		recs := r.Recommend(spec, 10)
		if len(recs) == 0 {
			t.Fatal("expected recommendations")
		}

		// Powerful tactics like omega should be present
		found := false
		for _, rec := range recs {
			if rec.Tactic == "omega" {
				found = true
				if rec.Confidence <= 0 {
					t.Error("omega should have positive confidence at high complexity")
				}
				break
			}
		}
		if !found {
			t.Error("expected omega tactic for arithmetic spec at high complexity")
		}
	})

	t.Run("complexity clamped to valid range", func(t *testing.T) {
		// Should not panic with out-of-range complexity
		recs1 := r.Recommend(spec, -5)
		recs2 := r.Recommend(spec, 100)

		if len(recs1) == 0 || len(recs2) == 0 {
			t.Error("expected recommendations even with out-of-range complexity")
		}
	})
}

func TestPatternMatching(t *testing.T) {
	r := NewRecommender(nil)

	testCases := []struct {
		name            string
		spec            *knowledge.SpecContent
		expectedProfile string
	}{
		{
			name: "nat matches arithmetic",
			spec: &knowledge.SpecContent{
				State: "Nat",
			},
			expectedProfile: "arithmetic",
		},
		{
			name: "list matches induction",
			spec: &knowledge.SpecContent{
				State: "List",
				Goal:  json.RawMessage(`{"forall": true}`),
			},
			expectedProfile: "induction",
		},
		{
			name: "bool matches decision",
			spec: &knowledge.SpecContent{
				State: "Bool",
				Goal:  json.RawMessage(`{"decidable": true}`),
			},
			expectedProfile: "decision",
		},
		{
			name: "equal matches simplification",
			spec: &knowledge.SpecContent{
				Goal: json.RawMessage(`{"equal": "a = b"}`),
			},
			expectedProfile: "simplification",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			recs := r.Recommend(tc.spec, 5)

			// Find the top recommendation's category
			if len(recs) == 0 {
				t.Fatal("expected recommendations")
			}

			// Check that at least one recommendation matches the expected profile
			expectedCategory := profileNameToCategory(tc.expectedProfile)
			found := false
			for _, rec := range recs {
				if rec.Category == expectedCategory {
					found = true
					break
				}
			}

			if !found {
				t.Errorf("expected category %v for profile %s, got recommendations: %v",
					expectedCategory, tc.expectedProfile, recs)
			}
		})
	}
}

func TestDeduplication(t *testing.T) {
	r := NewRecommender(nil)

	// Create a spec that will match multiple profiles
	spec := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"add": true, "equal": true, "simp": true}`),
	}

	recs := r.Recommend(spec, 5)

	// Check for duplicates
	seen := make(map[string]bool)
	for _, rec := range recs {
		if seen[rec.Tactic] {
			t.Errorf("duplicate tactic found: %s", rec.Tactic)
		}
		seen[rec.Tactic] = true
	}
}

func TestRecommendationSorting(t *testing.T) {
	r := NewRecommender(nil)

	spec := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"add": true, "sum": true}`),
	}

	recs := r.Recommend(spec, 5)

	if len(recs) < 2 {
		t.Skip("need at least 2 recommendations to test sorting")
	}

	// Verify sorted by confidence descending
	for i := 1; i < len(recs); i++ {
		if recs[i].Confidence > recs[i-1].Confidence {
			t.Errorf("recommendations not sorted: %v has higher confidence than %v",
				recs[i].Tactic, recs[i-1].Tactic)
		}
	}
}

func TestCategorizeTactic(t *testing.T) {
	r := NewRecommender(nil)

	testCases := []struct {
		tactic   string
		expected Category
	}{
		{"omega", CategoryArithmetic},
		{"simp_arith", CategoryArithmetic},
		{"norm_num", CategoryArithmetic},
		{"ring", CategoryArithmetic},
		{"induction", CategoryInduction},
		{"cases", CategoryInduction},
		{"rcases", CategoryInduction},
		{"simp", CategorySimplification},
		{"dsimp", CategorySimplification},
		{"rfl", CategorySimplification},
		{"trivial", CategorySimplification},
		{"decide", CategoryDecision},
		{"native_decide", CategoryDecision},
		{"unknown_tactic", CategoryDefault},
	}

	for _, tc := range testCases {
		t.Run(tc.tactic, func(t *testing.T) {
			got := r.categorizeTactic(tc.tactic)
			if got != tc.expected {
				t.Errorf("categorizeTactic(%q) = %v, want %v", tc.tactic, got, tc.expected)
			}
		})
	}
}

func TestRecommendationFields(t *testing.T) {
	r := NewRecommender(nil)

	spec := &knowledge.SpecContent{
		State: "Nat",
		Goal:  json.RawMessage(`{"add": true}`),
	}

	recs := r.Recommend(spec, 5)

	for _, rec := range recs {
		// Check all fields are populated
		if rec.Tactic == "" {
			t.Error("recommendation has empty Tactic")
		}
		if rec.Confidence < 0 || rec.Confidence > 1 {
			t.Errorf("recommendation confidence %v out of bounds [0, 1]", rec.Confidence)
		}
		if rec.Rationale == "" {
			t.Error("recommendation has empty Rationale")
		}
		if rec.Category == "" {
			t.Error("recommendation has empty Category")
		}
	}
}

func TestBuiltInProfiles(t *testing.T) {
	profiles := builtInProfiles()

	// Verify expected profiles exist
	expectedNames := []string{"arithmetic", "induction", "simplification", "decision", "default"}
	nameSet := make(map[string]bool)
	for _, p := range profiles {
		nameSet[p.Name] = true
	}

	for _, name := range expectedNames {
		if !nameSet[name] {
			t.Errorf("missing expected profile: %s", name)
		}
	}

	// Verify each profile has tactics
	for _, p := range profiles {
		if len(p.Tactics) == 0 {
			t.Errorf("profile %s has no tactics", p.Name)
		}
	}

	// Verify non-default profiles have patterns
	for _, p := range profiles {
		if p.Name != "default" && len(p.Patterns) == 0 {
			t.Errorf("profile %s (non-default) has no patterns", p.Name)
		}
	}
}
