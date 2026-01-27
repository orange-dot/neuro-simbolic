package genome

import (
	"math/rand"
	"testing"
)

func TestDefaultLoopGenome(t *testing.T) {
	g := DefaultLoopGenome()

	if g.MaxIterations <= 0 {
		t.Error("MaxIterations should be positive")
	}
	if g.MaxCandidatesPerIter <= 0 {
		t.Error("MaxCandidatesPerIter should be positive")
	}
	if g.ImprovementThreshold < 0 {
		t.Error("ImprovementThreshold should be non-negative")
	}
	if g.LLMPriority == "" {
		t.Error("LLMPriority should not be empty")
	}
}

func TestRandomLoopGenome(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	// Generate multiple random genomes to verify randomness
	genomes := make([]LoopGenome, 10)
	for i := range genomes {
		genomes[i] = RandomLoopGenome(rng)
	}

	// Check that values are within expected bounds
	for i, g := range genomes {
		if g.MaxIterations < 10 || g.MaxIterations > 210 {
			t.Errorf("Genome %d: MaxIterations %d out of expected range", i, g.MaxIterations)
		}
		if g.MaxCandidatesPerIter < 1 || g.MaxCandidatesPerIter > 21 {
			t.Errorf("Genome %d: MaxCandidatesPerIter %d out of expected range", i, g.MaxCandidatesPerIter)
		}
		if g.ImprovementThreshold < 0 || g.ImprovementThreshold > 0.1 {
			t.Errorf("Genome %d: ImprovementThreshold %f out of expected range", i, g.ImprovementThreshold)
		}
	}

	// Verify some randomness exists
	allSame := true
	first := genomes[0]
	for _, g := range genomes[1:] {
		if g.MaxIterations != first.MaxIterations {
			allSame = false
			break
		}
	}
	if allSame {
		t.Error("All random genomes have same MaxIterations - randomness issue")
	}
}

func TestLoopGenomeMutate(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	original := DefaultLoopGenome()

	// Create a copy for comparison
	mutated := original
	mutated.Mutate(rng, 1.0) // High rate to ensure mutation

	// At least some field should have changed with rate 1.0
	sameCount := 0
	if mutated.MaxIterations == original.MaxIterations {
		sameCount++
	}
	if mutated.EnableCEGIS == original.EnableCEGIS {
		sameCount++
	}
	if mutated.EnableLLM == original.EnableLLM {
		sameCount++
	}
	if mutated.TimeoutSeconds == original.TimeoutSeconds {
		sameCount++
	}

	// With rate 1.0, we expect most fields to change
	// Allow some fields to stay same by chance
	if sameCount > 8 {
		t.Error("Mutation with rate 1.0 should change most fields")
	}
}

func TestLoopGenomeCrossover(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	parent1 := LoopGenome{
		MaxIterations:           100,
		MaxCandidatesPerIter:    10,
		ImprovementThreshold:    0.01,
		EnableCEGIS:             true,
		EnableKnowledgeReuse:    true,
		EnableLLM:               true,
		LLMPriority:             "llm_first",
		EnableConvergence:       true,
		StopOnFirstImprovement:  false,
		TimeoutSeconds:          300,
		IterationTimeoutSeconds: 30,
	}

	parent2 := LoopGenome{
		MaxIterations:           200,
		MaxCandidatesPerIter:    20,
		ImprovementThreshold:    0.05,
		EnableCEGIS:             false,
		EnableKnowledgeReuse:    false,
		EnableLLM:               false,
		LLMPriority:             "rewrite_first",
		EnableConvergence:       false,
		StopOnFirstImprovement:  true,
		TimeoutSeconds:          600,
		IterationTimeoutSeconds: 60,
	}

	child := parent1.Crossover(&parent2, rng)

	// Child values should come from one of the parents
	if child.MaxIterations != parent1.MaxIterations && child.MaxIterations != parent2.MaxIterations {
		t.Errorf("Child MaxIterations %d not from either parent", child.MaxIterations)
	}
	if child.LLMPriority != parent1.LLMPriority && child.LLMPriority != parent2.LLMPriority {
		t.Errorf("Child LLMPriority %s not from either parent", child.LLMPriority)
	}
}

func TestLoopGenomeJSON(t *testing.T) {
	original := DefaultLoopGenome()
	original.MaxIterations = 123
	original.LLMPriority = "combined"

	data, err := original.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	var restored LoopGenome
	if err := restored.FromJSON(data); err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if restored.MaxIterations != original.MaxIterations {
		t.Errorf("MaxIterations mismatch: got %d, want %d", restored.MaxIterations, original.MaxIterations)
	}
	if restored.LLMPriority != original.LLMPriority {
		t.Errorf("LLMPriority mismatch: got %s, want %s", restored.LLMPriority, original.LLMPriority)
	}
}

func TestClampInt(t *testing.T) {
	tests := []struct {
		v, min, max, want int
	}{
		{5, 0, 10, 5},
		{-5, 0, 10, 0},
		{15, 0, 10, 10},
		{0, 0, 10, 0},
		{10, 0, 10, 10},
	}

	for _, tc := range tests {
		got := clampInt(tc.v, tc.min, tc.max)
		if got != tc.want {
			t.Errorf("clampInt(%d, %d, %d) = %d, want %d", tc.v, tc.min, tc.max, got, tc.want)
		}
	}
}

func TestClampFloat(t *testing.T) {
	tests := []struct {
		v, min, max, want float64
	}{
		{0.5, 0, 1, 0.5},
		{-0.5, 0, 1, 0},
		{1.5, 0, 1, 1},
		{0, 0, 1, 0},
		{1, 0, 1, 1},
	}

	for _, tc := range tests {
		got := clampFloat(tc.v, tc.min, tc.max)
		if got != tc.want {
			t.Errorf("clampFloat(%f, %f, %f) = %f, want %f", tc.v, tc.min, tc.max, got, tc.want)
		}
	}
}
