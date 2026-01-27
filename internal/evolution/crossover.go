package evolution

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/neurosymbolic/validator/internal/genome"
)

// CrossoverOperator combines genetic material from parent variants.
type CrossoverOperator struct {
	// CrossoverRate is the probability of performing crossover
	CrossoverRate float64

	// rng is the random number generator
	rng *rand.Rand
}

// NewCrossoverOperator creates a new crossover operator.
func NewCrossoverOperator(seed int64) *CrossoverOperator {
	return &CrossoverOperator{
		CrossoverRate: 0.7,
		rng:           rand.New(rand.NewSource(seed)),
	}
}

// Crossover combines two parents to create offspring.
func (c *CrossoverOperator) Crossover(parent1, parent2 *AgentVariant, childID string, generation int) *AgentVariant {
	if c.rng.Float64() > c.CrossoverRate {
		// No crossover - return mutated clone of random parent
		if c.rng.Float64() < 0.5 {
			clone := parent1.Clone()
			clone.ID = childID
			clone.Generation = generation
			clone.ParentIDs = []string{parent1.ID}
			return clone
		}
		clone := parent2.Clone()
		clone.ID = childID
		clone.Generation = generation
		clone.ParentIDs = []string{parent2.ID}
		return clone
	}

	// Perform crossover
	child := parent1.Crossover(parent2, childID, generation, c.rng)
	return child
}

// UniformCrossover performs gene-by-gene crossover with 50% probability.
func (c *CrossoverOperator) UniformCrossover(parent1, parent2 *AgentVariant, childID string, generation int) *AgentVariant {
	child := &AgentVariant{
		ID:         childID,
		Generation: generation,
		ParentIDs:  []string{parent1.ID, parent2.ID},
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}

	// Loop config - uniform crossover
	loopCrossover := parent1.LoopConfig.Crossover(&parent2.LoopConfig, c.rng)
	child.LoopConfig = loopCrossover

	// Rules config - uniform crossover
	rulesCrossover := parent1.RuleSets.Crossover(&parent2.RuleSets, c.rng)
	child.RuleSets = rulesCrossover

	// Prompts config - uniform crossover
	promptsCrossover := parent1.Prompts.Crossover(&parent2.Prompts, c.rng)
	child.Prompts = promptsCrossover

	// Strategy config - uniform crossover
	strategyCrossover := parent1.Strategy.Crossover(&parent2.Strategy, c.rng)
	child.Strategy = strategyCrossover

	child.MutationLog = append(child.MutationLog, Mutation{
		Type:        MutationCrossover,
		Target:      "all",
		Description: fmt.Sprintf("uniform crossover from %s and %s", parent1.ID, parent2.ID),
		Timestamp:   time.Now(),
	})

	return child
}

// SinglePointCrossover performs crossover at a single point.
func (c *CrossoverOperator) SinglePointCrossover(parent1, parent2 *AgentVariant, childID string, generation int) *AgentVariant {
	child := &AgentVariant{
		ID:         childID,
		Generation: generation,
		ParentIDs:  []string{parent1.ID, parent2.ID},
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}

	// Pick crossover point (which component to switch at)
	point := c.rng.Intn(4)

	// Before point: take from parent1, at/after point: take from parent2
	components := []int{0, 1, 2, 3}
	for _, i := range components {
		useParent1 := i < point
		switch i {
		case 0:
			if useParent1 {
				child.LoopConfig = parent1.LoopConfig
			} else {
				child.LoopConfig = parent2.LoopConfig
			}
		case 1:
			if useParent1 {
				child.RuleSets = parent1.RuleSets
			} else {
				child.RuleSets = parent2.RuleSets
			}
		case 2:
			if useParent1 {
				child.Prompts = parent1.Prompts
			} else {
				child.Prompts = parent2.Prompts
			}
		case 3:
			if useParent1 {
				child.Strategy = parent1.Strategy
			} else {
				child.Strategy = parent2.Strategy
			}
		}
	}

	child.MutationLog = append(child.MutationLog, Mutation{
		Type:        MutationCrossover,
		Target:      "all",
		Description: fmt.Sprintf("single-point crossover at %d from %s and %s", point, parent1.ID, parent2.ID),
		Timestamp:   time.Now(),
	})

	return child
}

// TwoPointCrossover performs crossover at two points.
func (c *CrossoverOperator) TwoPointCrossover(parent1, parent2 *AgentVariant, childID string, generation int) *AgentVariant {
	child := &AgentVariant{
		ID:         childID,
		Generation: generation,
		ParentIDs:  []string{parent1.ID, parent2.ID},
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}

	// Pick two crossover points
	p1 := c.rng.Intn(4)
	p2 := c.rng.Intn(4)
	if p1 > p2 {
		p1, p2 = p2, p1
	}

	// Before p1: parent1, between p1 and p2: parent2, after p2: parent1
	components := []int{0, 1, 2, 3}
	for _, i := range components {
		useParent2 := i >= p1 && i < p2
		switch i {
		case 0:
			if useParent2 {
				child.LoopConfig = parent2.LoopConfig
			} else {
				child.LoopConfig = parent1.LoopConfig
			}
		case 1:
			if useParent2 {
				child.RuleSets = parent2.RuleSets
			} else {
				child.RuleSets = parent1.RuleSets
			}
		case 2:
			if useParent2 {
				child.Prompts = parent2.Prompts
			} else {
				child.Prompts = parent1.Prompts
			}
		case 3:
			if useParent2 {
				child.Strategy = parent2.Strategy
			} else {
				child.Strategy = parent1.Strategy
			}
		}
	}

	child.MutationLog = append(child.MutationLog, Mutation{
		Type:        MutationCrossover,
		Target:      "all",
		Description: fmt.Sprintf("two-point crossover at %d,%d from %s and %s", p1, p2, parent1.ID, parent2.ID),
		Timestamp:   time.Now(),
	})

	return child
}

// BlendCrossover creates a child by blending numerical parameters.
func (c *CrossoverOperator) BlendCrossover(parent1, parent2 *AgentVariant, childID string, generation int) *AgentVariant {
	child := &AgentVariant{
		ID:         childID,
		Generation: generation,
		ParentIDs:  []string{parent1.ID, parent2.ID},
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}

	// Blend loop config
	child.LoopConfig = blendLoopConfig(parent1.LoopConfig, parent2.LoopConfig, c.rng)

	// Blend rules config
	child.RuleSets = blendRulesConfig(parent1.RuleSets, parent2.RuleSets, c.rng)

	// Blend prompts config
	child.Prompts = blendPromptsConfig(parent1.Prompts, parent2.Prompts, c.rng)

	// Blend strategy config
	child.Strategy = blendStrategyConfig(parent1.Strategy, parent2.Strategy, c.rng)

	child.MutationLog = append(child.MutationLog, Mutation{
		Type:        MutationCrossover,
		Target:      "all",
		Description: fmt.Sprintf("blend crossover from %s and %s", parent1.ID, parent2.ID),
		Timestamp:   time.Now(),
	})

	return child
}

// Helper functions for blend crossover
func blendLoopConfig(p1, p2 genome.LoopGenome, rng *rand.Rand) genome.LoopGenome {
	alpha := rng.Float64()
	return genome.LoopGenome{
		MaxIterations:           blendInt(p1.MaxIterations, p2.MaxIterations, alpha),
		MaxCandidatesPerIter:    blendInt(p1.MaxCandidatesPerIter, p2.MaxCandidatesPerIter, alpha),
		ImprovementThreshold:    blendFloat64(p1.ImprovementThreshold, p2.ImprovementThreshold, alpha),
		EnableCEGIS:             selectBool(p1.EnableCEGIS, p2.EnableCEGIS, rng),
		EnableKnowledgeReuse:    selectBool(p1.EnableKnowledgeReuse, p2.EnableKnowledgeReuse, rng),
		EnableLLM:               selectBool(p1.EnableLLM, p2.EnableLLM, rng),
		LLMPriority:             selectString(p1.LLMPriority, p2.LLMPriority, rng),
		EnableConvergence:       selectBool(p1.EnableConvergence, p2.EnableConvergence, rng),
		StopOnFirstImprovement:  selectBool(p1.StopOnFirstImprovement, p2.StopOnFirstImprovement, rng),
		TimeoutSeconds:          blendInt(p1.TimeoutSeconds, p2.TimeoutSeconds, alpha),
		IterationTimeoutSeconds: blendInt(p1.IterationTimeoutSeconds, p2.IterationTimeoutSeconds, alpha),
	}
}

func blendRulesConfig(p1, p2 genome.RulesGenome, rng *rand.Rand) genome.RulesGenome {
	alpha := rng.Float64()
	return genome.RulesGenome{
		RuleSetNames:             mergeStringSlices(p1.RuleSetNames, p2.RuleSetNames, rng),
		RulePriorities:           mergeIntMaps(p1.RulePriorities, p2.RulePriorities),
		EnabledCategories:        mergeStringSlices(p1.EnabledCategories, p2.EnabledCategories, rng),
		MaxRewriteDepth:          blendInt(p1.MaxRewriteDepth, p2.MaxRewriteDepth, alpha),
		MaxRewritesPerTerm:       blendInt(p1.MaxRewritesPerTerm, p2.MaxRewritesPerTerm, alpha),
		BidirectionalProbability: blendFloat64(p1.BidirectionalProbability, p2.BidirectionalProbability, alpha),
	}
}

func blendPromptsConfig(p1, p2 genome.PromptGenome, rng *rand.Rand) genome.PromptGenome {
	alpha := rng.Float64()
	return genome.PromptGenome{
		SystemPromptTemplate:    selectString(p1.SystemPromptTemplate, p2.SystemPromptTemplate, rng),
		CandidatePromptTemplate: selectString(p1.CandidatePromptTemplate, p2.CandidatePromptTemplate, rng),
		RepairPromptTemplate:    selectString(p1.RepairPromptTemplate, p2.RepairPromptTemplate, rng),
		Temperature:             blendFloat64(p1.Temperature, p2.Temperature, alpha),
		MaxTokens:               blendInt(p1.MaxTokens, p2.MaxTokens, alpha),
		TopP:                    blendFloat64(p1.TopP, p2.TopP, alpha),
		EnableChainOfThought:    selectBool(p1.EnableChainOfThought, p2.EnableChainOfThought, rng),
		NumCandidates:           blendInt(p1.NumCandidates, p2.NumCandidates, alpha),
	}
}

func blendStrategyConfig(p1, p2 genome.StrategyGenome, rng *rand.Rand) genome.StrategyGenome {
	alpha := rng.Float64()
	return genome.StrategyGenome{
		Type:                genome.StrategyType(selectString(string(p1.Type), string(p2.Type), rng)),
		ExplorationRate:     blendFloat64(p1.ExplorationRate, p2.ExplorationRate, alpha),
		NoveltyWeight:       blendFloat64(p1.NoveltyWeight, p2.NoveltyWeight, alpha),
		ElitismRate:         blendFloat64(p1.ElitismRate, p2.ElitismRate, alpha),
		DiversityPressure:   blendFloat64(p1.DiversityPressure, p2.DiversityPressure, alpha),
		StagnationThreshold: blendInt(p1.StagnationThreshold, p2.StagnationThreshold, alpha),
		RestartOnStagnation: selectBool(p1.RestartOnStagnation, p2.RestartOnStagnation, rng),
		AdaptiveDecay:       blendFloat64(p1.AdaptiveDecay, p2.AdaptiveDecay, alpha),
		MinExplorationRate:  blendFloat64(p1.MinExplorationRate, p2.MinExplorationRate, alpha),
	}
}

func blendInt(a, b int, alpha float64) int {
	return int(float64(a)*alpha + float64(b)*(1-alpha))
}

func blendFloat64(a, b, alpha float64) float64 {
	return a*alpha + b*(1-alpha)
}

func selectBool(a, b bool, rng *rand.Rand) bool {
	if rng.Float64() < 0.5 {
		return a
	}
	return b
}

func selectString(a, b string, rng *rand.Rand) string {
	if rng.Float64() < 0.5 {
		return a
	}
	return b
}

func mergeStringSlices(a, b []string, rng *rand.Rand) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, s := range a {
		if rng.Float64() < 0.7 {
			seen[s] = true
			result = append(result, s)
		}
	}
	for _, s := range b {
		if !seen[s] && rng.Float64() < 0.7 {
			result = append(result, s)
		}
	}

	if len(result) == 0 && len(a) > 0 {
		result = append(result, a[0])
	}
	return result
}

func mergeIntMaps(a, b map[string]int) map[string]int {
	result := make(map[string]int)
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		if existing, ok := result[k]; ok {
			result[k] = (existing + v) / 2
		} else {
			result[k] = v
		}
	}
	return result
}
