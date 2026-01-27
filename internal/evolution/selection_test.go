package evolution

import (
	"math/rand"
	"testing"
)

func TestTournamentSelection(t *testing.T) {
	selector := NewTournamentSelection(3)

	if selector.TournamentSize != 3 {
		t.Errorf("TournamentSize: expected 3, got %d", selector.TournamentSize)
	}

	// Create population
	population := make([]*AgentVariant, 10)
	for i := range population {
		population[i] = NewVariant("v"+string(rune('0'+i)), 0)
		population[i].Fitness = &VerifiedFitness{
			VerifiedUtility: float64(i) / 10.0,
		}
	}

	rng := rand.New(rand.NewSource(42))
	selected := selector.Select(population, 5, rng)

	if len(selected) != 5 {
		t.Errorf("Expected 5 selected, got %d", len(selected))
	}

	// All selected should be from population
	for _, s := range selected {
		found := false
		for _, p := range population {
			if s.ID == p.ID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Selected variant %s not in population", s.ID)
		}
	}
}

func TestTournamentSelectionEmpty(t *testing.T) {
	selector := NewTournamentSelection(3)
	rng := rand.New(rand.NewSource(42))

	selected := selector.Select(nil, 5, rng)
	if selected != nil {
		t.Error("Should return nil for empty population")
	}

	selected = selector.Select([]*AgentVariant{}, 5, rng)
	if selected != nil {
		t.Error("Should return nil for empty slice")
	}
}

func TestTournamentSelectionMinSize(t *testing.T) {
	selector := NewTournamentSelection(1) // Below minimum

	if selector.TournamentSize != 2 {
		t.Errorf("TournamentSize should be at least 2, got %d", selector.TournamentSize)
	}
}

func TestNoveltySelection(t *testing.T) {
	selector := NewNoveltySelection(5)

	if selector.K != 5 {
		t.Errorf("K: expected 5, got %d", selector.K)
	}

	// Create population with varied behaviors
	population := make([]*AgentVariant, 10)
	for i := range population {
		population[i] = NewVariant("v"+string(rune('0'+i)), 0)
		population[i].Fitness = &VerifiedFitness{
			ProofSuccessRate:   float64(i) / 10.0,
			AvgProofComplexity: float64(i * 10),
			NoveltyScore:       float64(i) / 20.0,
		}
		population[i].Strategy.ExplorationRate = float64(i) / 10.0
		population[i].RuleSets.EnabledCategories = make([]string, i%5+1)
	}

	rng := rand.New(rand.NewSource(42))
	selected := selector.Select(population, 3, rng)

	if len(selected) != 3 {
		t.Errorf("Expected 3 selected, got %d", len(selected))
	}
}

func TestNoveltySelectionAddToArchive(t *testing.T) {
	selector := NewNoveltySelection(5)

	population := make([]*AgentVariant, 5)
	for i := range population {
		population[i] = NewVariant("v"+string(rune('0'+i)), 0)
		population[i].Fitness = &VerifiedFitness{
			ProofSuccessRate: float64(i) / 5.0,
		}
	}

	// Add a very different variant
	novel := NewVariant("novel", 0)
	novel.Fitness = &VerifiedFitness{
		ProofSuccessRate:   0.99,
		AvgProofComplexity: 1000, // Very different
		NoveltyScore:       1.0,
	}
	novel.Strategy.ExplorationRate = 0.99

	selector.AddToArchive(novel, 0.0, population) // Low threshold

	if len(selector.NoveltyArchive) != 1 {
		t.Errorf("Archive should have 1 variant, got %d", len(selector.NoveltyArchive))
	}
}

func TestElitistSelection(t *testing.T) {
	selector := NewElitistSelection(0.2)

	if selector.EliteRatio != 0.2 {
		t.Errorf("EliteRatio: expected 0.2, got %f", selector.EliteRatio)
	}

	population := make([]*AgentVariant, 10)
	for i := range population {
		population[i] = NewVariant("v"+string(rune('0'+i)), 0)
		population[i].Fitness = &VerifiedFitness{
			VerifiedUtility: float64(i) / 10.0,
		}
	}

	rng := rand.New(rand.NewSource(42))
	selected := selector.Select(population, 3, rng)

	if len(selected) != 3 {
		t.Errorf("Expected 3 selected, got %d", len(selected))
	}

	// Should be the top 3 by fitness
	for i := 1; i < len(selected); i++ {
		if selected[i].Fitness.VerifiedUtility > selected[i-1].Fitness.VerifiedUtility {
			t.Error("Elites should be sorted by fitness descending")
		}
	}

	// Highest fitness variant should be first
	if selected[0].Fitness.VerifiedUtility < 0.8 {
		t.Error("First elite should have high fitness")
	}
}

func TestElitistSelectionBounds(t *testing.T) {
	// Negative ratio
	selector := NewElitistSelection(-0.5)
	if selector.EliteRatio != 0 {
		t.Error("Negative ratio should be clamped to 0")
	}

	// Above 1
	selector = NewElitistSelection(1.5)
	if selector.EliteRatio != 1 {
		t.Error("Ratio above 1 should be clamped to 1")
	}
}

func TestMAPElitesSelection(t *testing.T) {
	archive := NewArchive(100, 5)

	// Add variants to different niches
	for i := 0; i < 20; i++ {
		v := NewVariant("v"+string(rune('a'+(i%26))), 0)
		v.Fitness = &VerifiedFitness{
			ProofSuccessRate:   float64(i%10) / 10.0,
			AvgProofComplexity: float64((i % 5) * 20),
			NoveltyScore:       float64(i%5) / 5.0,
			VerifiedUtility:    float64(i) / 20.0,
		}
		archive.Add(v)
	}

	selector := NewMAPElitesSelection(archive)
	rng := rand.New(rand.NewSource(42))

	selected := selector.Select(nil, 5, rng) // population ignored, uses archive
	if len(selected) != 5 {
		t.Errorf("Expected 5 selected, got %d", len(selected))
	}
}

func TestMAPElitesSelectionNilArchive(t *testing.T) {
	selector := NewMAPElitesSelection(nil)
	rng := rand.New(rand.NewSource(42))

	selected := selector.Select(nil, 5, rng)
	if selected != nil {
		t.Error("Should return nil for nil archive")
	}
}

func TestCombinedSelection(t *testing.T) {
	tournament := NewTournamentSelection(3)
	elitist := NewElitistSelection(0.2)

	selector := NewCombinedSelection(
		[]SelectionStrategy{tournament, elitist},
		[]float64{0.7, 0.3},
	)

	if len(selector.Strategies) != 2 {
		t.Errorf("Expected 2 strategies, got %d", len(selector.Strategies))
	}

	population := make([]*AgentVariant, 20)
	for i := range population {
		population[i] = NewVariant("v"+string(rune('a'+i)), 0)
		population[i].Fitness = &VerifiedFitness{
			VerifiedUtility: float64(i) / 20.0,
		}
	}

	rng := rand.New(rand.NewSource(42))
	selected := selector.Select(population, 10, rng)

	if len(selected) != 10 {
		t.Errorf("Expected 10 selected, got %d", len(selected))
	}
}

func TestCombinedSelectionDefaultWeights(t *testing.T) {
	tournament := NewTournamentSelection(3)
	elitist := NewElitistSelection(0.2)

	// No weights provided
	selector := NewCombinedSelection(
		[]SelectionStrategy{tournament, elitist},
		nil,
	)

	if len(selector.Weights) != 2 {
		t.Errorf("Should create default weights, got %d", len(selector.Weights))
	}

	// Should be equal weights
	if selector.Weights[0] != 0.5 || selector.Weights[1] != 0.5 {
		t.Error("Default weights should be equal")
	}
}

func TestEuclideanDistance(t *testing.T) {
	tests := []struct {
		a, b     []float64
		expected float64
	}{
		{[]float64{0, 0}, []float64{3, 4}, 5.0},
		{[]float64{1, 1}, []float64{1, 1}, 0.0},
		{[]float64{0, 0, 0}, []float64{1, 1, 1}, 1.732},
	}

	for _, tc := range tests {
		dist := euclideanDistance(tc.a, tc.b)
		if dist < tc.expected-0.01 || dist > tc.expected+0.01 {
			t.Errorf("Distance(%v, %v) = %f, expected %f", tc.a, tc.b, dist, tc.expected)
		}
	}

	// Different lengths should return max
	dist := euclideanDistance([]float64{1, 2}, []float64{1, 2, 3})
	if dist < 1e308 {
		t.Error("Different lengths should return MaxFloat64")
	}
}
