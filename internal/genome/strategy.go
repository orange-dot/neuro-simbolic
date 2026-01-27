package genome

import (
	"encoding/json"
	"math/rand"
)

// StrategyType defines the overall search strategy.
type StrategyType string

const (
	StrategyExploitFirst  StrategyType = "exploit_first"
	StrategyExploreFirst  StrategyType = "explore_first"
	StrategyBalanced      StrategyType = "balanced"
	StrategyAdaptive      StrategyType = "adaptive"
	StrategyNoveltySearch StrategyType = "novelty_search"
)

// StrategyGenome represents evolvable search strategy parameters.
type StrategyGenome struct {
	// Type is the overall strategy type
	Type StrategyType `json:"type"`

	// ExplorationRate controls exploration vs exploitation (0-1)
	ExplorationRate float64 `json:"exploration_rate"`

	// NoveltyWeight weights novelty in fitness calculation
	NoveltyWeight float64 `json:"novelty_weight"`

	// ElitismRate is the fraction of top performers preserved
	ElitismRate float64 `json:"elitism_rate"`

	// DiversityPressure controls how much diversity is maintained
	DiversityPressure float64 `json:"diversity_pressure"`

	// StagnationThreshold triggers strategy adaptation
	StagnationThreshold int `json:"stagnation_threshold"`

	// RestartOnStagnation enables population restart
	RestartOnStagnation bool `json:"restart_on_stagnation"`

	// AdaptiveDecay reduces exploration over time
	AdaptiveDecay float64 `json:"adaptive_decay"`

	// MinExplorationRate is the floor for exploration
	MinExplorationRate float64 `json:"min_exploration_rate"`
}

// DefaultStrategyGenome returns a StrategyGenome with sensible defaults.
func DefaultStrategyGenome() StrategyGenome {
	return StrategyGenome{
		Type:                StrategyBalanced,
		ExplorationRate:     0.3,
		NoveltyWeight:       0.2,
		ElitismRate:         0.1,
		DiversityPressure:   0.3,
		StagnationThreshold: 10,
		RestartOnStagnation: false,
		AdaptiveDecay:       0.99,
		MinExplorationRate:  0.05,
	}
}

// RandomStrategyGenome creates a randomized StrategyGenome.
func RandomStrategyGenome(rng *rand.Rand) StrategyGenome {
	types := []StrategyType{
		StrategyExploitFirst,
		StrategyExploreFirst,
		StrategyBalanced,
		StrategyAdaptive,
		StrategyNoveltySearch,
	}
	return StrategyGenome{
		Type:                types[rng.Intn(len(types))],
		ExplorationRate:     rng.Float64() * 0.6,
		NoveltyWeight:       rng.Float64() * 0.5,
		ElitismRate:         rng.Float64() * 0.3,
		DiversityPressure:   rng.Float64() * 0.5,
		StagnationThreshold: rng.Intn(20) + 3,
		RestartOnStagnation: rng.Float64() > 0.5,
		AdaptiveDecay:       0.9 + rng.Float64()*0.09,
		MinExplorationRate:  rng.Float64() * 0.1,
	}
}

// Mutate applies random mutations to the genome.
func (g *StrategyGenome) Mutate(rng *rand.Rand, rate float64) {
	types := []StrategyType{
		StrategyExploitFirst,
		StrategyExploreFirst,
		StrategyBalanced,
		StrategyAdaptive,
		StrategyNoveltySearch,
	}

	if rng.Float64() < rate*0.3 { // Less frequent type changes
		g.Type = types[rng.Intn(len(types))]
	}
	if rng.Float64() < rate {
		g.ExplorationRate = clampFloat(g.ExplorationRate+(rng.Float64()-0.5)*0.1, 0, 1)
	}
	if rng.Float64() < rate {
		g.NoveltyWeight = clampFloat(g.NoveltyWeight+(rng.Float64()-0.5)*0.1, 0, 1)
	}
	if rng.Float64() < rate {
		g.ElitismRate = clampFloat(g.ElitismRate+(rng.Float64()-0.5)*0.05, 0, 0.5)
	}
	if rng.Float64() < rate {
		g.DiversityPressure = clampFloat(g.DiversityPressure+(rng.Float64()-0.5)*0.1, 0, 1)
	}
	if rng.Float64() < rate {
		g.StagnationThreshold = clampInt(g.StagnationThreshold+rng.Intn(5)-2, 1, 50)
	}
	if rng.Float64() < rate {
		g.RestartOnStagnation = !g.RestartOnStagnation
	}
	if rng.Float64() < rate {
		g.AdaptiveDecay = clampFloat(g.AdaptiveDecay+(rng.Float64()-0.5)*0.02, 0.8, 0.999)
	}
	if rng.Float64() < rate {
		g.MinExplorationRate = clampFloat(g.MinExplorationRate+(rng.Float64()-0.5)*0.02, 0, 0.2)
	}

	// Ensure min <= current exploration rate
	if g.MinExplorationRate > g.ExplorationRate {
		g.MinExplorationRate = g.ExplorationRate
	}
}

// Crossover creates offspring by combining two parent genomes.
func (g *StrategyGenome) Crossover(other *StrategyGenome, rng *rand.Rand) StrategyGenome {
	child := StrategyGenome{}

	if rng.Float64() < 0.5 {
		child.Type = g.Type
	} else {
		child.Type = other.Type
	}

	child.ExplorationRate = blendFloat(g.ExplorationRate, other.ExplorationRate, rng)
	child.NoveltyWeight = blendFloat(g.NoveltyWeight, other.NoveltyWeight, rng)
	child.ElitismRate = blendFloat(g.ElitismRate, other.ElitismRate, rng)
	child.DiversityPressure = blendFloat(g.DiversityPressure, other.DiversityPressure, rng)
	child.AdaptiveDecay = blendFloat(g.AdaptiveDecay, other.AdaptiveDecay, rng)
	child.MinExplorationRate = blendFloat(g.MinExplorationRate, other.MinExplorationRate, rng)

	if rng.Float64() < 0.5 {
		child.StagnationThreshold = g.StagnationThreshold
	} else {
		child.StagnationThreshold = other.StagnationThreshold
	}
	if rng.Float64() < 0.5 {
		child.RestartOnStagnation = g.RestartOnStagnation
	} else {
		child.RestartOnStagnation = other.RestartOnStagnation
	}

	// Ensure consistency
	if child.MinExplorationRate > child.ExplorationRate {
		child.MinExplorationRate = child.ExplorationRate
	}

	return child
}

// EffectiveExplorationRate returns the current exploration rate for a given generation.
func (g *StrategyGenome) EffectiveExplorationRate(generation int) float64 {
	if g.Type != StrategyAdaptive {
		return g.ExplorationRate
	}
	// Decay exploration over time
	decayed := g.ExplorationRate * pow(g.AdaptiveDecay, float64(generation))
	if decayed < g.MinExplorationRate {
		return g.MinExplorationRate
	}
	return decayed
}

func pow(base, exp float64) float64 {
	result := 1.0
	for exp > 0 {
		if exp >= 1 {
			result *= base
			exp -= 1
		} else {
			// Approximate for fractional exponent
			result *= 1 + exp*(base-1)
			break
		}
	}
	return result
}

// ToJSON serializes the genome.
func (g *StrategyGenome) ToJSON() (json.RawMessage, error) {
	return json.Marshal(g)
}

// FromJSON deserializes the genome.
func (g *StrategyGenome) FromJSON(data json.RawMessage) error {
	return json.Unmarshal(data, g)
}
