package evolution

import (
	"math/rand"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/internal/genome"
	"github.com/neurosymbolic/validator/internal/verify"
)

func TestNewVariant(t *testing.T) {
	v := NewVariant("test_id", 5)

	if v.ID != "test_id" {
		t.Errorf("ID mismatch: got %s", v.ID)
	}
	if v.Generation != 5 {
		t.Errorf("Generation mismatch: got %d", v.Generation)
	}
	if v.Fitness != nil {
		t.Error("Fitness should be nil initially")
	}
	if v.Metadata == nil {
		t.Error("Metadata should be initialized")
	}
	if v.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestNewRandomVariant(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	variants := make([]*AgentVariant, 5)
	for i := range variants {
		variants[i] = NewRandomVariant("v"+string(rune('0'+i)), i, rng)
	}

	// Check basic fields
	for i, v := range variants {
		if v.ID != "v"+string(rune('0'+i)) {
			t.Errorf("Variant %d: ID mismatch", i)
		}
		if v.Generation != i {
			t.Errorf("Variant %d: Generation mismatch", i)
		}
	}

	// Check randomness - at least some variation
	allSame := true
	for i := 1; i < len(variants); i++ {
		if variants[i].LoopConfig.MaxIterations != variants[0].LoopConfig.MaxIterations {
			allSame = false
			break
		}
	}
	if allSame {
		t.Error("Random variants should have some variation")
	}
}

func TestVariantClone(t *testing.T) {
	original := NewVariant("original", 3)
	original.ParentIDs = []string{"parent1", "parent2"}
	original.Metadata["key"] = "value"
	original.LoopConfig.MaxIterations = 999

	clone := original.Clone()

	// Check fields are copied
	if clone.ID != original.ID {
		t.Error("Clone ID should match")
	}
	if clone.Generation != original.Generation {
		t.Error("Clone Generation should match")
	}
	if len(clone.ParentIDs) != len(original.ParentIDs) {
		t.Error("Clone ParentIDs should match")
	}
	if clone.LoopConfig.MaxIterations != original.LoopConfig.MaxIterations {
		t.Error("Clone LoopConfig should match")
	}

	// Verify deep copy - modify clone shouldn't affect original
	clone.ParentIDs[0] = "modified"
	if original.ParentIDs[0] == "modified" {
		t.Error("Clone should be a deep copy")
	}

	clone.Metadata["key"] = "modified"
	if original.Metadata["key"] == "modified" {
		t.Error("Clone metadata should be a deep copy")
	}

	// Fitness should not be copied
	if clone.Fitness != nil {
		t.Error("Clone should not copy Fitness")
	}
}

func TestVariantMutate(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	v := NewVariant("test", 0)
	original := v.LoopConfig.MaxIterations

	v.Mutate(rng, 1.0) // High mutation rate

	// Check mutation log
	if len(v.MutationLog) == 0 {
		t.Error("Mutation should be logged")
	}
	if v.MutationLog[0].Type != MutationPoint {
		t.Errorf("Expected point mutation, got %s", v.MutationLog[0].Type)
	}

	// Something should have changed with high rate
	changed := v.LoopConfig.MaxIterations != original ||
		v.Strategy.ExplorationRate != genome.DefaultStrategyGenome().ExplorationRate

	if !changed {
		t.Error("High mutation rate should cause some change")
	}
}

func TestVariantCrossover(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	parent1 := NewVariant("p1", 5)
	parent1.LoopConfig.MaxIterations = 100
	parent1.Strategy.ExplorationRate = 0.1

	parent2 := NewVariant("p2", 5)
	parent2.LoopConfig.MaxIterations = 200
	parent2.Strategy.ExplorationRate = 0.9

	child := parent1.Crossover(parent2, "child", 6, rng)

	// Check child fields
	if child.ID != "child" {
		t.Errorf("Child ID: expected 'child', got %s", child.ID)
	}
	if child.Generation != 6 {
		t.Errorf("Child Generation: expected 6, got %d", child.Generation)
	}
	if len(child.ParentIDs) != 2 {
		t.Errorf("Child should have 2 parents, got %d", len(child.ParentIDs))
	}
	if child.ParentIDs[0] != "p1" || child.ParentIDs[1] != "p2" {
		t.Error("Child parent IDs mismatch")
	}

	// Check mutation log
	if len(child.MutationLog) == 0 {
		t.Error("Crossover should be logged")
	}
	if child.MutationLog[0].Type != MutationCrossover {
		t.Errorf("Expected crossover mutation type, got %s", child.MutationLog[0].Type)
	}

	// Values should come from one of the parents
	if child.LoopConfig.MaxIterations != 100 && child.LoopConfig.MaxIterations != 200 {
		t.Errorf("Child MaxIterations %d not from either parent", child.LoopConfig.MaxIterations)
	}
}

func TestVariantIsEvaluated(t *testing.T) {
	v := NewVariant("test", 0)

	if v.IsEvaluated() {
		t.Error("Should not be evaluated initially")
	}

	v.Fitness = &VerifiedFitness{
		ProofSuccessRate: 0.5,
	}

	if !v.IsEvaluated() {
		t.Error("Should be evaluated after setting Fitness")
	}
}

func TestVerifiedFitnessComputeUtility(t *testing.T) {
	tests := []struct {
		name          string
		fitness       *VerifiedFitness
		noveltyWeight float64
		minExpected   float64
		maxExpected   float64
	}{
		{
			name: "perfect proof rate",
			fitness: &VerifiedFitness{
				ProofSuccessRate: 1.0,
				CapabilityProofs: []*verify.CapabilityProof{},
			},
			noveltyWeight: 0.2,
			minExpected:   0.9,
			maxExpected:   1.0,
		},
		{
			name: "zero proof rate",
			fitness: &VerifiedFitness{
				ProofSuccessRate: 0.0,
			},
			noveltyWeight: 0.2,
			minExpected:   0.0,
			maxExpected:   0.1,
		},
		{
			name: "with novel capabilities",
			fitness: &VerifiedFitness{
				ProofSuccessRate: 0.5,
				CapabilityProofs: []*verify.CapabilityProof{
					{Name: "cap1", Certificate: &verify.ProofCertificate{SpecHash: "a"}},
					{Name: "cap2", Certificate: &verify.ProofCertificate{SpecHash: "b"}},
				},
			},
			noveltyWeight: 0.2,
			minExpected:   0.5,
			maxExpected:   0.8,
		},
		{
			name: "high complexity penalty",
			fitness: &VerifiedFitness{
				ProofSuccessRate:   1.0,
				AvgProofComplexity: 1000, // Very high
			},
			noveltyWeight: 0.2,
			minExpected:   0.85, // Some penalty
			maxExpected:   1.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.fitness.ComputeVerifiedUtility(tc.noveltyWeight)
			utility := tc.fitness.VerifiedUtility

			if utility < tc.minExpected || utility > tc.maxExpected {
				t.Errorf("Utility %f not in expected range [%f, %f]",
					utility, tc.minExpected, tc.maxExpected)
			}
		})
	}
}

func TestVerifiedFitnessIsBetterThan(t *testing.T) {
	f1 := &VerifiedFitness{VerifiedUtility: 0.8}
	f2 := &VerifiedFitness{VerifiedUtility: 0.6}
	var fNil *VerifiedFitness

	if !f1.IsBetterThan(f2) {
		t.Error("0.8 should be better than 0.6")
	}
	if f2.IsBetterThan(f1) {
		t.Error("0.6 should not be better than 0.8")
	}
	if !f1.IsBetterThan(fNil) {
		t.Error("Any fitness should be better than nil")
	}
}

func TestVariantJSON(t *testing.T) {
	original := NewVariant("json_test", 7)
	original.LoopConfig.MaxIterations = 123
	original.Strategy.Type = genome.StrategyNoveltySearch
	original.MutationLog = append(original.MutationLog, Mutation{
		Type:        MutationPoint,
		Target:      "test",
		Description: "test mutation",
		Timestamp:   time.Now(),
	})

	data, err := original.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	restored, err := FromJSON(data)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if restored.ID != original.ID {
		t.Errorf("ID mismatch: got %s, want %s", restored.ID, original.ID)
	}
	if restored.Generation != original.Generation {
		t.Errorf("Generation mismatch: got %d, want %d", restored.Generation, original.Generation)
	}
	if restored.LoopConfig.MaxIterations != original.LoopConfig.MaxIterations {
		t.Errorf("MaxIterations mismatch: got %d, want %d",
			restored.LoopConfig.MaxIterations, original.LoopConfig.MaxIterations)
	}
	if restored.Strategy.Type != original.Strategy.Type {
		t.Errorf("Strategy.Type mismatch: got %s, want %s",
			restored.Strategy.Type, original.Strategy.Type)
	}
	if len(restored.MutationLog) != len(original.MutationLog) {
		t.Errorf("MutationLog length mismatch: got %d, want %d",
			len(restored.MutationLog), len(original.MutationLog))
	}
}
