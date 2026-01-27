package genome

import (
	"encoding/json"
	"math/rand"
	"strings"
)

// PromptGenome represents evolvable LLM prompt configurations.
type PromptGenome struct {
	// SystemPromptTemplate is the system message template
	SystemPromptTemplate string `json:"system_prompt_template"`

	// CandidatePromptTemplate is the template for candidate generation
	CandidatePromptTemplate string `json:"candidate_prompt_template"`

	// RepairPromptTemplate is the template for repair suggestions
	RepairPromptTemplate string `json:"repair_prompt_template"`

	// Temperature controls LLM sampling
	Temperature float64 `json:"temperature"`

	// MaxTokens limits response length
	MaxTokens int `json:"max_tokens"`

	// TopP for nucleus sampling
	TopP float64 `json:"top_p"`

	// EnableChainOfThought enables step-by-step reasoning
	EnableChainOfThought bool `json:"enable_chain_of_thought"`

	// NumCandidates is how many candidates to generate per call
	NumCandidates int `json:"num_candidates"`
}

// DefaultPromptGenome returns a PromptGenome with sensible defaults.
func DefaultPromptGenome() PromptGenome {
	return PromptGenome{
		SystemPromptTemplate: `You are a formal verification assistant. Generate mathematically sound transformations that preserve correctness.`,
		CandidatePromptTemplate: `Given specification:
{{.Spec}}

Current candidate:
{{.Candidate}}

Generate an improved transformation that satisfies the specification while optimizing for {{.Objective}}.`,
		RepairPromptTemplate: `The following proof attempt failed:
{{.Diagnostics}}

Original candidate:
{{.Candidate}}

Suggest a repair that addresses the verification errors.`,
		Temperature:          0.7,
		MaxTokens:            2048,
		TopP:                 0.95,
		EnableChainOfThought: true,
		NumCandidates:        3,
	}
}

// RandomPromptGenome creates a randomized PromptGenome.
func RandomPromptGenome(rng *rand.Rand) PromptGenome {
	g := DefaultPromptGenome()
	g.Temperature = 0.3 + rng.Float64()*0.7
	g.MaxTokens = 512 + rng.Intn(3584)
	g.TopP = 0.7 + rng.Float64()*0.3
	g.EnableChainOfThought = rng.Float64() > 0.3
	g.NumCandidates = rng.Intn(5) + 1
	return g
}

// Mutate applies random mutations to the genome.
func (g *PromptGenome) Mutate(rng *rand.Rand, rate float64) {
	if rng.Float64() < rate {
		g.Temperature = clampFloat(g.Temperature+(rng.Float64()-0.5)*0.2, 0.1, 1.5)
	}
	if rng.Float64() < rate {
		g.MaxTokens = clampInt(g.MaxTokens+rng.Intn(513)-256, 256, 8192)
	}
	if rng.Float64() < rate {
		g.TopP = clampFloat(g.TopP+(rng.Float64()-0.5)*0.1, 0.5, 1.0)
	}
	if rng.Float64() < rate {
		g.EnableChainOfThought = !g.EnableChainOfThought
	}
	if rng.Float64() < rate {
		g.NumCandidates = clampInt(g.NumCandidates+rng.Intn(3)-1, 1, 10)
	}

	// Prompt template mutations (add/remove emphasis, formatting hints)
	if rng.Float64() < rate*0.5 {
		g.mutatePromptTemplate(rng)
	}
}

func (g *PromptGenome) mutatePromptTemplate(rng *rand.Rand) {
	modifiers := []string{
		"\nBe precise and rigorous.",
		"\nFocus on correctness over efficiency.",
		"\nConsider edge cases carefully.",
		"\nProvide step-by-step reasoning.",
		"\nMinimize complexity.",
	}
	target := rng.Intn(3)
	modifier := modifiers[rng.Intn(len(modifiers))]

	switch target {
	case 0:
		if !strings.Contains(g.SystemPromptTemplate, modifier) && len(g.SystemPromptTemplate) < 500 {
			g.SystemPromptTemplate += modifier
		}
	case 1:
		if !strings.Contains(g.CandidatePromptTemplate, modifier) && len(g.CandidatePromptTemplate) < 1000 {
			g.CandidatePromptTemplate += modifier
		}
	case 2:
		if !strings.Contains(g.RepairPromptTemplate, modifier) && len(g.RepairPromptTemplate) < 500 {
			g.RepairPromptTemplate += modifier
		}
	}
}

// Crossover creates offspring by combining two parent genomes.
func (g *PromptGenome) Crossover(other *PromptGenome, rng *rand.Rand) PromptGenome {
	child := PromptGenome{}

	// Blend numerical parameters
	child.Temperature = blendFloat(g.Temperature, other.Temperature, rng)
	child.MaxTokens = blendInt(g.MaxTokens, other.MaxTokens, rng)
	child.TopP = blendFloat(g.TopP, other.TopP, rng)
	child.NumCandidates = blendInt(g.NumCandidates, other.NumCandidates, rng)

	if rng.Float64() < 0.5 {
		child.EnableChainOfThought = g.EnableChainOfThought
	} else {
		child.EnableChainOfThought = other.EnableChainOfThought
	}

	// Select prompt templates from either parent
	if rng.Float64() < 0.5 {
		child.SystemPromptTemplate = g.SystemPromptTemplate
	} else {
		child.SystemPromptTemplate = other.SystemPromptTemplate
	}
	if rng.Float64() < 0.5 {
		child.CandidatePromptTemplate = g.CandidatePromptTemplate
	} else {
		child.CandidatePromptTemplate = other.CandidatePromptTemplate
	}
	if rng.Float64() < 0.5 {
		child.RepairPromptTemplate = g.RepairPromptTemplate
	} else {
		child.RepairPromptTemplate = other.RepairPromptTemplate
	}

	return child
}

func blendFloat(a, b float64, rng *rand.Rand) float64 {
	alpha := rng.Float64()
	return a*alpha + b*(1-alpha)
}

func blendInt(a, b int, rng *rand.Rand) int {
	alpha := rng.Float64()
	return int(float64(a)*alpha + float64(b)*(1-alpha))
}

// ToJSON serializes the genome.
func (g *PromptGenome) ToJSON() (json.RawMessage, error) {
	return json.Marshal(g)
}

// FromJSON deserializes the genome.
func (g *PromptGenome) FromJSON(data json.RawMessage) error {
	return json.Unmarshal(data, g)
}
