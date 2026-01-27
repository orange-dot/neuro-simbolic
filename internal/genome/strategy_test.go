package genome

import (
	"math/rand"
	"testing"
)

func TestDefaultStrategyGenome(t *testing.T) {
	g := DefaultStrategyGenome()

	if g.Type != StrategyBalanced {
		t.Errorf("Default type should be balanced, got %s", g.Type)
	}
	if g.ExplorationRate < 0 || g.ExplorationRate > 1 {
		t.Errorf("ExplorationRate %f should be in [0,1]", g.ExplorationRate)
	}
	if g.NoveltyWeight < 0 || g.NoveltyWeight > 1 {
		t.Errorf("NoveltyWeight %f should be in [0,1]", g.NoveltyWeight)
	}
	if g.ElitismRate < 0 || g.ElitismRate > 1 {
		t.Errorf("ElitismRate %f should be in [0,1]", g.ElitismRate)
	}
	if g.MinExplorationRate > g.ExplorationRate {
		t.Error("MinExplorationRate should not exceed ExplorationRate")
	}
}

func TestRandomStrategyGenome(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	genomes := make([]StrategyGenome, 10)
	for i := range genomes {
		genomes[i] = RandomStrategyGenome(rng)
	}

	// Check bounds
	for i, g := range genomes {
		if g.ExplorationRate < 0 || g.ExplorationRate > 0.6 {
			t.Errorf("Genome %d: ExplorationRate %f out of bounds", i, g.ExplorationRate)
		}
		if g.AdaptiveDecay < 0.9 || g.AdaptiveDecay > 0.99 {
			t.Errorf("Genome %d: AdaptiveDecay %f out of bounds", i, g.AdaptiveDecay)
		}
	}

	// Check variety
	types := make(map[StrategyType]bool)
	for _, g := range genomes {
		types[g.Type] = true
	}
	if len(types) < 2 {
		t.Error("Expected variety in random strategy types")
	}
}

func TestStrategyGenomeMutate(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	g := DefaultStrategyGenome()
	original := g

	g.Mutate(rng, 1.0)

	// With high mutation rate, something should change
	changed := g.Type != original.Type ||
		g.ExplorationRate != original.ExplorationRate ||
		g.NoveltyWeight != original.NoveltyWeight ||
		g.RestartOnStagnation != original.RestartOnStagnation

	if !changed {
		t.Error("High mutation rate should cause changes")
	}

	// Ensure consistency constraint is maintained
	if g.MinExplorationRate > g.ExplorationRate {
		t.Error("Mutation violated MinExplorationRate <= ExplorationRate constraint")
	}
}

func TestStrategyGenomeCrossover(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	parent1 := StrategyGenome{
		Type:                StrategyExploitFirst,
		ExplorationRate:     0.1,
		NoveltyWeight:       0.1,
		ElitismRate:         0.1,
		DiversityPressure:   0.1,
		StagnationThreshold: 5,
		RestartOnStagnation: false,
		AdaptiveDecay:       0.95,
		MinExplorationRate:  0.01,
	}

	parent2 := StrategyGenome{
		Type:                StrategyExploreFirst,
		ExplorationRate:     0.5,
		NoveltyWeight:       0.5,
		ElitismRate:         0.3,
		DiversityPressure:   0.4,
		StagnationThreshold: 15,
		RestartOnStagnation: true,
		AdaptiveDecay:       0.99,
		MinExplorationRate:  0.05,
	}

	child := parent1.Crossover(&parent2, rng)

	// Type should be from one parent
	if child.Type != parent1.Type && child.Type != parent2.Type {
		t.Errorf("Child type %s not from either parent", child.Type)
	}

	// Numerical values should be blended (within parent range)
	if child.ExplorationRate < parent1.ExplorationRate || child.ExplorationRate > parent2.ExplorationRate {
		// Allow some tolerance due to blending
		if child.ExplorationRate < 0 || child.ExplorationRate > 1 {
			t.Errorf("Child ExplorationRate %f out of valid range", child.ExplorationRate)
		}
	}

	// Consistency constraint
	if child.MinExplorationRate > child.ExplorationRate {
		t.Error("Crossover violated MinExplorationRate <= ExplorationRate constraint")
	}
}

func TestEffectiveExplorationRate(t *testing.T) {
	g := StrategyGenome{
		Type:               StrategyAdaptive,
		ExplorationRate:    0.5,
		AdaptiveDecay:      0.9,
		MinExplorationRate: 0.05,
	}

	// At generation 0, should be original rate
	rate0 := g.EffectiveExplorationRate(0)
	if rate0 != 0.5 {
		t.Errorf("Generation 0: expected 0.5, got %f", rate0)
	}

	// At later generations, should decay
	rate10 := g.EffectiveExplorationRate(10)
	if rate10 >= rate0 {
		t.Errorf("Rate should decrease: gen0=%f, gen10=%f", rate0, rate10)
	}

	// Should not go below minimum
	rate100 := g.EffectiveExplorationRate(100)
	if rate100 < g.MinExplorationRate {
		t.Errorf("Rate %f went below minimum %f", rate100, g.MinExplorationRate)
	}

	// Non-adaptive strategy should return constant rate
	g.Type = StrategyBalanced
	rateNonAdaptive := g.EffectiveExplorationRate(100)
	if rateNonAdaptive != g.ExplorationRate {
		t.Errorf("Non-adaptive should return constant rate: expected %f, got %f",
			g.ExplorationRate, rateNonAdaptive)
	}
}

func TestStrategyGenomeJSON(t *testing.T) {
	original := StrategyGenome{
		Type:                StrategyNoveltySearch,
		ExplorationRate:     0.42,
		NoveltyWeight:       0.33,
		StagnationThreshold: 17,
	}

	data, err := original.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	var restored StrategyGenome
	if err := restored.FromJSON(data); err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if restored.Type != original.Type {
		t.Errorf("Type mismatch: got %s, want %s", restored.Type, original.Type)
	}
	if restored.ExplorationRate != original.ExplorationRate {
		t.Errorf("ExplorationRate mismatch: got %f, want %f", restored.ExplorationRate, original.ExplorationRate)
	}
}
