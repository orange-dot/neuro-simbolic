// Package genome provides evolvable genome representations for Schmidhuber2.
package genome

import (
	"encoding/json"
	"math/rand"
)

// LoopGenome represents evolvable parameters for improvement.LoopConfig.
type LoopGenome struct {
	MaxIterations           int     `json:"max_iterations"`
	MaxCandidatesPerIter    int     `json:"max_candidates_per_iter"`
	ImprovementThreshold    float64 `json:"improvement_threshold"`
	EnableCEGIS             bool    `json:"enable_cegis"`
	EnableKnowledgeReuse    bool    `json:"enable_knowledge_reuse"`
	EnableLLM               bool    `json:"enable_llm"`
	LLMPriority             string  `json:"llm_priority"` // "llm_first", "rewrite_first", "combined"
	EnableConvergence       bool    `json:"enable_convergence"`
	StopOnFirstImprovement  bool    `json:"stop_on_first_improvement"`
	TimeoutSeconds          int     `json:"timeout_seconds"`
	IterationTimeoutSeconds int     `json:"iteration_timeout_seconds"`
}

// DefaultLoopGenome returns a LoopGenome with sensible defaults.
func DefaultLoopGenome() LoopGenome {
	return LoopGenome{
		MaxIterations:           100,
		MaxCandidatesPerIter:    10,
		ImprovementThreshold:    0.01,
		EnableCEGIS:             true,
		EnableKnowledgeReuse:    true,
		EnableLLM:               true,
		LLMPriority:             "combined",
		EnableConvergence:       true,
		StopOnFirstImprovement:  false,
		TimeoutSeconds:          300,
		IterationTimeoutSeconds: 30,
	}
}

// RandomLoopGenome creates a randomized LoopGenome for population initialization.
func RandomLoopGenome(rng *rand.Rand) LoopGenome {
	priorities := []string{"llm_first", "rewrite_first", "combined"}
	return LoopGenome{
		MaxIterations:           rng.Intn(200) + 10,
		MaxCandidatesPerIter:    rng.Intn(20) + 1,
		ImprovementThreshold:    rng.Float64() * 0.1,
		EnableCEGIS:             rng.Float64() > 0.3,
		EnableKnowledgeReuse:    rng.Float64() > 0.2,
		EnableLLM:               rng.Float64() > 0.3,
		LLMPriority:             priorities[rng.Intn(len(priorities))],
		EnableConvergence:       rng.Float64() > 0.3,
		StopOnFirstImprovement:  rng.Float64() > 0.7,
		TimeoutSeconds:          rng.Intn(600) + 60,
		IterationTimeoutSeconds: rng.Intn(60) + 5,
	}
}

// Mutate applies random mutations to the genome.
func (g *LoopGenome) Mutate(rng *rand.Rand, rate float64) {
	if rng.Float64() < rate {
		g.MaxIterations = clampInt(g.MaxIterations+rng.Intn(21)-10, 1, 500)
	}
	if rng.Float64() < rate {
		g.MaxCandidatesPerIter = clampInt(g.MaxCandidatesPerIter+rng.Intn(5)-2, 1, 50)
	}
	if rng.Float64() < rate {
		g.ImprovementThreshold = clampFloat(g.ImprovementThreshold+(rng.Float64()-0.5)*0.02, 0, 0.5)
	}
	if rng.Float64() < rate {
		g.EnableCEGIS = !g.EnableCEGIS
	}
	if rng.Float64() < rate {
		g.EnableKnowledgeReuse = !g.EnableKnowledgeReuse
	}
	if rng.Float64() < rate {
		g.EnableLLM = !g.EnableLLM
	}
	if rng.Float64() < rate {
		priorities := []string{"llm_first", "rewrite_first", "combined"}
		g.LLMPriority = priorities[rng.Intn(len(priorities))]
	}
	if rng.Float64() < rate {
		g.EnableConvergence = !g.EnableConvergence
	}
	if rng.Float64() < rate {
		g.StopOnFirstImprovement = !g.StopOnFirstImprovement
	}
	if rng.Float64() < rate {
		g.TimeoutSeconds = clampInt(g.TimeoutSeconds+rng.Intn(61)-30, 30, 1200)
	}
	if rng.Float64() < rate {
		g.IterationTimeoutSeconds = clampInt(g.IterationTimeoutSeconds+rng.Intn(11)-5, 1, 120)
	}
}

// Crossover creates offspring by combining two parent genomes.
func (g *LoopGenome) Crossover(other *LoopGenome, rng *rand.Rand) LoopGenome {
	child := LoopGenome{}
	if rng.Float64() < 0.5 {
		child.MaxIterations = g.MaxIterations
	} else {
		child.MaxIterations = other.MaxIterations
	}
	if rng.Float64() < 0.5 {
		child.MaxCandidatesPerIter = g.MaxCandidatesPerIter
	} else {
		child.MaxCandidatesPerIter = other.MaxCandidatesPerIter
	}
	if rng.Float64() < 0.5 {
		child.ImprovementThreshold = g.ImprovementThreshold
	} else {
		child.ImprovementThreshold = other.ImprovementThreshold
	}
	if rng.Float64() < 0.5 {
		child.EnableCEGIS = g.EnableCEGIS
	} else {
		child.EnableCEGIS = other.EnableCEGIS
	}
	if rng.Float64() < 0.5 {
		child.EnableKnowledgeReuse = g.EnableKnowledgeReuse
	} else {
		child.EnableKnowledgeReuse = other.EnableKnowledgeReuse
	}
	if rng.Float64() < 0.5 {
		child.EnableLLM = g.EnableLLM
	} else {
		child.EnableLLM = other.EnableLLM
	}
	if rng.Float64() < 0.5 {
		child.LLMPriority = g.LLMPriority
	} else {
		child.LLMPriority = other.LLMPriority
	}
	if rng.Float64() < 0.5 {
		child.EnableConvergence = g.EnableConvergence
	} else {
		child.EnableConvergence = other.EnableConvergence
	}
	if rng.Float64() < 0.5 {
		child.StopOnFirstImprovement = g.StopOnFirstImprovement
	} else {
		child.StopOnFirstImprovement = other.StopOnFirstImprovement
	}
	if rng.Float64() < 0.5 {
		child.TimeoutSeconds = g.TimeoutSeconds
	} else {
		child.TimeoutSeconds = other.TimeoutSeconds
	}
	if rng.Float64() < 0.5 {
		child.IterationTimeoutSeconds = g.IterationTimeoutSeconds
	} else {
		child.IterationTimeoutSeconds = other.IterationTimeoutSeconds
	}
	return child
}

// ToJSON serializes the genome.
func (g *LoopGenome) ToJSON() (json.RawMessage, error) {
	return json.Marshal(g)
}

// FromJSON deserializes the genome.
func (g *LoopGenome) FromJSON(data json.RawMessage) error {
	return json.Unmarshal(data, g)
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
