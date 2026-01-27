package evolution

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/neurosymbolic/validator/internal/genome"
)

// MutationOperator applies mutations to variants.
type MutationOperator struct {
	// DefaultRate is the default mutation rate
	DefaultRate float64

	// AdaptiveMutation adjusts rate based on fitness
	AdaptiveMutation bool

	// MinRate is the minimum mutation rate
	MinRate float64

	// MaxRate is the maximum mutation rate
	MaxRate float64

	// rng is the random number generator
	rng *rand.Rand
}

// NewMutationOperator creates a new mutation operator.
func NewMutationOperator(seed int64) *MutationOperator {
	return &MutationOperator{
		DefaultRate:      0.1,
		AdaptiveMutation: true,
		MinRate:          0.01,
		MaxRate:          0.5,
		rng:              rand.New(rand.NewSource(seed)),
	}
}

// Mutate applies mutations to a variant.
func (m *MutationOperator) Mutate(v *AgentVariant, rate float64) *AgentVariant {
	if rate <= 0 {
		rate = m.DefaultRate
	}

	// Clone the variant
	mutant := v.Clone()
	mutant.Generation = v.Generation + 1

	// Apply component-specific mutations
	mutant.LoopConfig.Mutate(m.rng, rate)
	mutant.RuleSets.Mutate(m.rng, rate)
	mutant.Prompts.Mutate(m.rng, rate)
	mutant.Strategy.Mutate(m.rng, rate)

	// Record mutation
	mutant.MutationLog = append(mutant.MutationLog, Mutation{
		Type:        MutationPoint,
		Target:      "all",
		Description: fmt.Sprintf("point mutation with rate %.3f", rate),
		Timestamp:   time.Now(),
	})

	// Clear fitness (needs re-evaluation)
	mutant.Fitness = nil

	return mutant
}

// MutateComponent applies mutation to a specific genome component.
func (m *MutationOperator) MutateComponent(v *AgentVariant, component string, rate float64) *AgentVariant {
	if rate <= 0 {
		rate = m.DefaultRate
	}

	mutant := v.Clone()
	mutant.Generation = v.Generation + 1

	switch component {
	case "loop":
		mutant.LoopConfig.Mutate(m.rng, rate)
	case "rules":
		mutant.RuleSets.Mutate(m.rng, rate)
	case "prompts":
		mutant.Prompts.Mutate(m.rng, rate)
	case "strategy":
		mutant.Strategy.Mutate(m.rng, rate)
	default:
		// Mutate all
		mutant.LoopConfig.Mutate(m.rng, rate)
		mutant.RuleSets.Mutate(m.rng, rate)
		mutant.Prompts.Mutate(m.rng, rate)
		mutant.Strategy.Mutate(m.rng, rate)
	}

	mutant.MutationLog = append(mutant.MutationLog, Mutation{
		Type:        MutationPoint,
		Target:      component,
		Description: fmt.Sprintf("component mutation on %s with rate %.3f", component, rate),
		Timestamp:   time.Now(),
	})

	mutant.Fitness = nil
	return mutant
}

// AdaptiveRate computes a mutation rate based on fitness and generation.
func (m *MutationOperator) AdaptiveRate(fitness float64, generation int, stagnationCount int) float64 {
	if !m.AdaptiveMutation {
		return m.DefaultRate
	}

	rate := m.DefaultRate

	// Increase rate if stagnating
	if stagnationCount > 0 {
		rate += 0.05 * float64(stagnationCount)
	}

	// Higher rate for low fitness variants
	if fitness < 0.3 {
		rate *= 1.5
	} else if fitness > 0.8 {
		rate *= 0.5
	}

	// Decrease rate over time (exploitation)
	decay := 1.0 - 0.01*float64(generation)
	if decay < 0.5 {
		decay = 0.5
	}
	rate *= decay

	// Clamp to bounds
	if rate < m.MinRate {
		rate = m.MinRate
	}
	if rate > m.MaxRate {
		rate = m.MaxRate
	}

	return rate
}

// StructuralMutation applies larger structural changes.
func (m *MutationOperator) StructuralMutation(v *AgentVariant) *AgentVariant {
	mutant := v.Clone()
	mutant.Generation = v.Generation + 1

	// Pick a random structural mutation
	mutationType := m.rng.Intn(4)

	switch mutationType {
	case 0:
		// Reset loop config to random
		mutant.LoopConfig = genome.RandomLoopGenome(m.rng)
		mutant.MutationLog = append(mutant.MutationLog, Mutation{
			Type:        MutationStructure,
			Target:      "loop",
			Description: "reset loop config to random",
			Timestamp:   time.Now(),
		})

	case 1:
		// Reset rules config to random
		mutant.RuleSets = genome.RandomRulesGenome(m.rng)
		mutant.MutationLog = append(mutant.MutationLog, Mutation{
			Type:        MutationStructure,
			Target:      "rules",
			Description: "reset rules config to random",
			Timestamp:   time.Now(),
		})

	case 2:
		// Reset strategy to random
		mutant.Strategy = genome.RandomStrategyGenome(m.rng)
		mutant.MutationLog = append(mutant.MutationLog, Mutation{
			Type:        MutationStructure,
			Target:      "strategy",
			Description: "reset strategy to random",
			Timestamp:   time.Now(),
		})

	case 3:
		// Heavy mutation on all components
		mutant.LoopConfig.Mutate(m.rng, 0.5)
		mutant.RuleSets.Mutate(m.rng, 0.5)
		mutant.Prompts.Mutate(m.rng, 0.5)
		mutant.Strategy.Mutate(m.rng, 0.5)
		mutant.MutationLog = append(mutant.MutationLog, Mutation{
			Type:        MutationStructure,
			Target:      "all",
			Description: "heavy mutation (rate 0.5) on all components",
			Timestamp:   time.Now(),
		})
	}

	mutant.Fitness = nil
	return mutant
}

// RandomVariant creates a completely random variant.
func (m *MutationOperator) RandomVariant(id string, generation int) *AgentVariant {
	return &AgentVariant{
		ID:         id,
		Generation: generation,
		LoopConfig: genome.RandomLoopGenome(m.rng),
		RuleSets:   genome.RandomRulesGenome(m.rng),
		Prompts:    genome.RandomPromptGenome(m.rng),
		Strategy:   genome.RandomStrategyGenome(m.rng),
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
		MutationLog: []Mutation{{
			Type:        MutationRandom,
			Target:      "all",
			Description: "created random variant",
			Timestamp:   time.Now(),
		}},
	}
}
