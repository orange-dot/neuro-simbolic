package transfer

import (
	"encoding/json"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

func TestNewTransferCandidate(t *testing.T) {
	t.Run("with valid nodes", func(t *testing.T) {
		proofNode := knowledge.NewNode(knowledge.NodeProof, "test_proof")
		proofContent := knowledge.ProofContent{
			Tactics:    []string{"simp", "omega"},
			LeanCode:   "theorem test := by simp; omega",
			Success:    true,
			DurationMs: 50,
		}
		proofNode.SetContent(proofContent)

		specNode := knowledge.NewNode(knowledge.NodeSpec, "test_spec")
		specContent := knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le"}`),
		}
		specNode.SetContent(specContent)

		candidate, err := NewTransferCandidate(proofNode, specNode, 0.85)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if candidate.ProofNode != proofNode {
			t.Error("proof node not set correctly")
		}
		if candidate.SpecNode != specNode {
			t.Error("spec node not set correctly")
		}
		if candidate.Similarity != 0.85 {
			t.Errorf("expected similarity 0.85, got %f", candidate.Similarity)
		}
		if candidate.ProofContent == nil {
			t.Error("proof content should be parsed")
		}
		if candidate.SpecContent == nil {
			t.Error("spec content should be parsed")
		}
		if len(candidate.ProofContent.Tactics) != 2 {
			t.Errorf("expected 2 tactics, got %d", len(candidate.ProofContent.Tactics))
		}
	})

	t.Run("with nil nodes", func(t *testing.T) {
		candidate, err := NewTransferCandidate(nil, nil, 0.5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if candidate.ProofContent != nil {
			t.Error("proof content should be nil for nil node")
		}
		if candidate.SpecContent != nil {
			t.Error("spec content should be nil for nil node")
		}
	})

	t.Run("with invalid content", func(t *testing.T) {
		proofNode := knowledge.NewNode(knowledge.NodeProof, "invalid")
		proofNode.Content = json.RawMessage(`invalid json`)

		candidate, err := NewTransferCandidate(proofNode, nil, 0.5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should not crash, just leave content nil
		if candidate.ProofContent != nil {
			t.Error("proof content should be nil for invalid content")
		}
	})
}

func TestTransferCandidate_GetTactics(t *testing.T) {
	t.Run("with tactics", func(t *testing.T) {
		candidate := &TransferCandidate{
			ProofContent: &knowledge.ProofContent{
				Tactics: []string{"simp", "omega", "done"},
			},
		}

		tactics := candidate.GetTactics()
		if len(tactics) != 3 {
			t.Errorf("expected 3 tactics, got %d", len(tactics))
		}
		if tactics[0] != "simp" {
			t.Errorf("expected first tactic 'simp', got '%s'", tactics[0])
		}
	})

	t.Run("without proof content", func(t *testing.T) {
		candidate := &TransferCandidate{}

		tactics := candidate.GetTactics()
		if tactics != nil {
			t.Error("expected nil tactics for nil proof content")
		}
	})
}

func TestTransferCandidate_GetLeanCode(t *testing.T) {
	t.Run("with code", func(t *testing.T) {
		candidate := &TransferCandidate{
			ProofContent: &knowledge.ProofContent{
				LeanCode: "theorem test := by simp",
			},
		}

		code := candidate.GetLeanCode()
		if code != "theorem test := by simp" {
			t.Errorf("unexpected lean code: %s", code)
		}
	})

	t.Run("without proof content", func(t *testing.T) {
		candidate := &TransferCandidate{}

		code := candidate.GetLeanCode()
		if code != "" {
			t.Error("expected empty string for nil proof content")
		}
	})
}

func TestTransferCandidate_IsDirectlyTransferable(t *testing.T) {
	t.Run("trivial diff", func(t *testing.T) {
		candidate := &TransferCandidate{
			Diff: &SpecDiff{Magnitude: DiffTrivial},
		}

		if !candidate.IsDirectlyTransferable() {
			t.Error("should be directly transferable for trivial diff")
		}
	})

	t.Run("minor diff", func(t *testing.T) {
		candidate := &TransferCandidate{
			Diff: &SpecDiff{Magnitude: DiffMinor},
		}

		if candidate.IsDirectlyTransferable() {
			t.Error("should not be directly transferable for minor diff")
		}
	})

	t.Run("nil diff", func(t *testing.T) {
		candidate := &TransferCandidate{}

		if candidate.IsDirectlyTransferable() {
			t.Error("should not be directly transferable with nil diff")
		}
	})
}

func TestDefaultRanker(t *testing.T) {
	ranker := DefaultRanker()

	if ranker.SimilarityWeight <= 0 {
		t.Error("similarity weight should be positive")
	}
	if ranker.TacticCountWeight <= 0 {
		t.Error("tactic count weight should be positive")
	}
	if ranker.DiffMagnitudeWeight <= 0 {
		t.Error("diff magnitude weight should be positive")
	}
	if ranker.SuccessRateWeight <= 0 {
		t.Error("success rate weight should be positive")
	}

	// Weights should sum to approximately 1.0
	total := ranker.SimilarityWeight + ranker.TacticCountWeight +
		ranker.DiffMagnitudeWeight + ranker.SuccessRateWeight
	if total < 0.9 || total > 1.1 {
		t.Errorf("weights should sum to ~1.0, got %f", total)
	}
}

func TestCandidateRanker_RankCandidates(t *testing.T) {
	ranker := DefaultRanker()

	targetSpec := &knowledge.SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le"}`),
	}

	// Create candidates with different characteristics
	candidates := []*TransferCandidate{
		{
			Similarity: 0.5,
			ProofContent: &knowledge.ProofContent{
				Tactics: []string{"simp", "omega", "ring", "done", "sorry", "trivial", "assumption", "exact", "apply", "intro"},
				Success: true,
			},
			SpecContent: &knowledge.SpecContent{State: "Nat"},
		},
		{
			Similarity: 0.9, // Higher similarity
			ProofContent: &knowledge.ProofContent{
				Tactics: []string{"simp"}, // Simpler proof
				Success: true,
			},
			SpecContent: &knowledge.SpecContent{State: "Nat"},
		},
		{
			Similarity: 0.7,
			ProofContent: &knowledge.ProofContent{
				Tactics: []string{"omega", "done"},
				Success: true,
			},
			SpecContent: &knowledge.SpecContent{State: "Nat"},
		},
	}

	ranked := ranker.RankCandidates(candidates, targetSpec)

	if len(ranked) != 3 {
		t.Fatalf("expected 3 candidates, got %d", len(ranked))
	}

	// Higher similarity + simpler proof should rank first
	if ranked[0].Similarity != 0.9 {
		t.Error("expected highest similarity candidate to rank first")
	}

	// All should have transfer scores computed
	for i, c := range ranked {
		if c.TransferScore == 0 {
			t.Errorf("candidate %d should have non-zero transfer score", i)
		}
	}

	// Should be sorted by transfer score descending
	for i := 1; i < len(ranked); i++ {
		if ranked[i].TransferScore > ranked[i-1].TransferScore {
			t.Error("candidates should be sorted by transfer score descending")
		}
	}
}

func TestCandidateRanker_RankCandidates_Empty(t *testing.T) {
	ranker := DefaultRanker()
	targetSpec := &knowledge.SpecContent{State: "Nat"}

	ranked := ranker.RankCandidates(nil, targetSpec)
	if ranked != nil {
		t.Error("expected nil for nil candidates")
	}

	ranked = ranker.RankCandidates([]*TransferCandidate{}, targetSpec)
	if len(ranked) != 0 {
		t.Error("expected empty slice for empty candidates")
	}
}

func TestFilterTransferable(t *testing.T) {
	candidates := []*TransferCandidate{
		{
			Similarity:   0.9,
			ProofContent: &knowledge.ProofContent{Success: true},
			Diff:         &SpecDiff{Magnitude: DiffTrivial},
		},
		{
			Similarity:   0.8,
			ProofContent: &knowledge.ProofContent{Success: true},
			Diff:         &SpecDiff{Magnitude: DiffMinor},
		},
		{
			Similarity:   0.7,
			ProofContent: &knowledge.ProofContent{Success: false}, // Failed proof
			Diff:         &SpecDiff{Magnitude: DiffTrivial},
		},
		{
			Similarity:   0.9,
			ProofContent: &knowledge.ProofContent{Success: true},
			Diff:         &SpecDiff{Magnitude: DiffStructural}, // Structural change
		},
		{
			Similarity:   0.5, // Below threshold
			ProofContent: &knowledge.ProofContent{Success: true},
			Diff:         &SpecDiff{Magnitude: DiffTrivial},
		},
	}

	filtered := FilterTransferable(candidates, 0.6)

	// Should only include successful proofs above threshold without structural changes
	if len(filtered) != 2 {
		t.Errorf("expected 2 transferable candidates, got %d", len(filtered))
	}

	for _, c := range filtered {
		if !c.ProofContent.Success {
			t.Error("filtered should only include successful proofs")
		}
		if c.Similarity < 0.6 {
			t.Error("filtered should only include above-threshold candidates")
		}
		if c.Diff != nil && c.Diff.Magnitude == DiffStructural {
			t.Error("filtered should not include structural changes")
		}
	}
}

func TestBestCandidate(t *testing.T) {
	t.Run("returns first suitable", func(t *testing.T) {
		candidates := []*TransferCandidate{
			{
				Similarity:    0.9,
				TransferScore: 0.85,
				ProofContent:  &knowledge.ProofContent{Success: true},
				Diff:          &SpecDiff{Magnitude: DiffTrivial},
			},
			{
				Similarity:    0.8,
				TransferScore: 0.75,
				ProofContent:  &knowledge.ProofContent{Success: true},
				Diff:          &SpecDiff{Magnitude: DiffMinor},
			},
		}

		best := BestCandidate(candidates, 0.7)
		if best == nil {
			t.Fatal("expected to find best candidate")
		}
		if best.Similarity != 0.9 {
			t.Error("expected first candidate to be best")
		}
	})

	t.Run("returns nil when none suitable", func(t *testing.T) {
		candidates := []*TransferCandidate{
			{
				Similarity:   0.5, // Below threshold
				ProofContent: &knowledge.ProofContent{Success: true},
				Diff:         &SpecDiff{Magnitude: DiffTrivial},
			},
		}

		best := BestCandidate(candidates, 0.7)
		if best != nil {
			t.Error("expected nil when no candidates meet threshold")
		}
	})

	t.Run("empty candidates", func(t *testing.T) {
		best := BestCandidate(nil, 0.7)
		if best != nil {
			t.Error("expected nil for nil candidates")
		}

		best = BestCandidate([]*TransferCandidate{}, 0.7)
		if best != nil {
			t.Error("expected nil for empty candidates")
		}
	})
}

func TestCandidatesForMagnitude(t *testing.T) {
	candidates := []*TransferCandidate{
		{Diff: &SpecDiff{Magnitude: DiffTrivial}},
		{Diff: &SpecDiff{Magnitude: DiffMinor}},
		{Diff: &SpecDiff{Magnitude: DiffTrivial}},
		{Diff: &SpecDiff{Magnitude: DiffMajor}},
		{Diff: nil}, // No diff
	}

	trivial := CandidatesForMagnitude(candidates, DiffTrivial)
	if len(trivial) != 2 {
		t.Errorf("expected 2 trivial candidates, got %d", len(trivial))
	}

	minor := CandidatesForMagnitude(candidates, DiffMinor)
	if len(minor) != 1 {
		t.Errorf("expected 1 minor candidate, got %d", len(minor))
	}

	structural := CandidatesForMagnitude(candidates, DiffStructural)
	if len(structural) != 0 {
		t.Errorf("expected 0 structural candidates, got %d", len(structural))
	}
}

func TestMagnitudeToScore(t *testing.T) {
	tests := []struct {
		magnitude DiffMagnitude
		minScore  float64
		maxScore  float64
	}{
		{DiffTrivial, 1.0, 1.0},
		{DiffMinor, 0.7, 0.8},
		{DiffMajor, 0.3, 0.5},
		{DiffStructural, 0.0, 0.2},
		{DiffMagnitude("unknown"), 0.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(string(tt.magnitude), func(t *testing.T) {
			score := magnitudeToScore(tt.magnitude)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("score %f not in expected range [%f, %f]", score, tt.minScore, tt.maxScore)
			}
		})
	}
}

func TestMin(t *testing.T) {
	if min(1, 2) != 1 {
		t.Error("min(1, 2) should be 1")
	}
	if min(5, 3) != 3 {
		t.Error("min(5, 3) should be 3")
	}
	if min(4, 4) != 4 {
		t.Error("min(4, 4) should be 4")
	}
	if min(-1, 1) != -1 {
		t.Error("min(-1, 1) should be -1")
	}
}
