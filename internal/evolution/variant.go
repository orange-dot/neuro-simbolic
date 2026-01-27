// Package evolution implements formally verified evolutionary self-improvement.
package evolution

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/neurosymbolic/validator/internal/genome"
	"github.com/neurosymbolic/validator/internal/verify"
)

// AgentVariant represents an evolvable agent configuration.
type AgentVariant struct {
	// ID uniquely identifies this variant
	ID string `json:"id"`

	// Generation is when this variant was created
	Generation int `json:"generation"`

	// ParentIDs tracks lineage
	ParentIDs []string `json:"parent_ids,omitempty"`

	// MutationLog records what mutations were applied
	MutationLog []Mutation `json:"mutation_log,omitempty"`

	// Genome components
	LoopConfig genome.LoopGenome     `json:"loop_config"`
	RuleSets   genome.RulesGenome    `json:"rule_sets"`
	Prompts    genome.PromptGenome   `json:"prompts"`
	Strategy   genome.StrategyGenome `json:"strategy"`

	// Fitness is set after evaluation
	Fitness *VerifiedFitness `json:"fitness,omitempty"`

	// Metadata stores arbitrary additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// CreatedAt is when this variant was created
	CreatedAt time.Time `json:"created_at"`
}

// Mutation describes a single mutation operation.
type Mutation struct {
	// Type is the mutation category
	Type MutationType `json:"type"`

	// Target is what was mutated (e.g., "loop_config", "rule_sets")
	Target string `json:"target"`

	// Description explains what changed
	Description string `json:"description"`

	// Timestamp is when the mutation occurred
	Timestamp time.Time `json:"timestamp"`
}

// MutationType categorizes mutations.
type MutationType string

const (
	MutationPoint     MutationType = "point"
	MutationStructure MutationType = "structure"
	MutationCrossover MutationType = "crossover"
	MutationRandom    MutationType = "random"
)

// VerifiedFitness holds formally verified fitness metrics.
type VerifiedFitness struct {
	// ProofSuccessRate is the percentage of specs proven (0-1)
	ProofSuccessRate float64 `json:"proof_success_rate"`

	// SuccessProofs are unforgeable Lean proofs
	SuccessProofs []*verify.ProofCertificate `json:"success_proofs"`

	// CapabilityProofs demonstrate novel capabilities
	CapabilityProofs []*verify.CapabilityProof `json:"capability_proofs"`

	// EmpiricalScore is informational only (not used for selection)
	EmpiricalScore float64 `json:"empirical_score"`

	// VerifiedUtility is the selection criterion
	VerifiedUtility float64 `json:"verified_utility"`

	// NoveltyScore measures behavioral diversity (deprecated: use ProofNoveltyScore)
	NoveltyScore float64 `json:"novelty_score"`

	// ProofNoveltyScore measures novelty based on proof capabilities
	// This is computed independently from behavioral novelty
	ProofNoveltyScore float64 `json:"proof_novelty_score"`

	// BehavioralNoveltyScore measures novelty based on behavior descriptors
	// Computed by selection strategies without circular dependencies
	BehavioralNoveltyScore float64 `json:"behavioral_novelty_score"`

	// AvgProofComplexity is the average proof complexity
	AvgProofComplexity float64 `json:"avg_proof_complexity"`

	// AvgProofTime is the average verification time
	AvgProofTime time.Duration `json:"avg_proof_time"`

	// TotalEvaluationTime is how long evaluation took
	TotalEvaluationTime time.Duration `json:"total_evaluation_time"`

	// EvaluatedAt is when fitness was computed
	EvaluatedAt time.Time `json:"evaluated_at"`
}

// NewVariant creates a new agent variant.
func NewVariant(id string, generation int) *AgentVariant {
	return &AgentVariant{
		ID:         id,
		Generation: generation,
		LoopConfig: genome.DefaultLoopGenome(),
		RuleSets:   genome.DefaultRulesGenome(),
		Prompts:    genome.DefaultPromptGenome(),
		Strategy:   genome.DefaultStrategyGenome(),
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}
}

// NewRandomVariant creates a randomized variant.
func NewRandomVariant(id string, generation int, rng *rand.Rand) *AgentVariant {
	return &AgentVariant{
		ID:         id,
		Generation: generation,
		LoopConfig: genome.RandomLoopGenome(rng),
		RuleSets:   genome.RandomRulesGenome(rng),
		Prompts:    genome.RandomPromptGenome(rng),
		Strategy:   genome.RandomStrategyGenome(rng),
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}
}

// Clone creates a deep copy of the variant.
func (v *AgentVariant) Clone() *AgentVariant {
	clone := &AgentVariant{
		ID:         v.ID,
		Generation: v.Generation,
		ParentIDs:  make([]string, len(v.ParentIDs)),
		LoopConfig: v.LoopConfig,
		RuleSets:   v.RuleSets,
		Prompts:    v.Prompts,
		Strategy:   v.Strategy,
		Metadata:   make(map[string]interface{}),
		CreatedAt:  v.CreatedAt,
	}
	copy(clone.ParentIDs, v.ParentIDs)
	for k, val := range v.Metadata {
		clone.Metadata[k] = val
	}
	// Deep copy mutation log
	if len(v.MutationLog) > 0 {
		clone.MutationLog = make([]Mutation, len(v.MutationLog))
		copy(clone.MutationLog, v.MutationLog)
	}
	// Don't copy fitness - it needs to be re-evaluated
	return clone
}

// Mutate applies random mutations to all genome components.
func (v *AgentVariant) Mutate(rng *rand.Rand, rate float64) {
	v.LoopConfig.Mutate(rng, rate)
	v.RuleSets.Mutate(rng, rate)
	v.Prompts.Mutate(rng, rate)
	v.Strategy.Mutate(rng, rate)

	v.MutationLog = append(v.MutationLog, Mutation{
		Type:        MutationPoint,
		Target:      "all",
		Description: fmt.Sprintf("point mutation with rate %.2f", rate),
		Timestamp:   time.Now(),
	})
}

// Crossover creates offspring by combining with another variant.
func (v *AgentVariant) Crossover(other *AgentVariant, childID string, generation int, rng *rand.Rand) *AgentVariant {
	child := &AgentVariant{
		ID:         childID,
		Generation: generation,
		ParentIDs:  []string{v.ID, other.ID},
		LoopConfig: v.LoopConfig.Crossover(&other.LoopConfig, rng),
		RuleSets:   v.RuleSets.Crossover(&other.RuleSets, rng),
		Prompts:    v.Prompts.Crossover(&other.Prompts, rng),
		Strategy:   v.Strategy.Crossover(&other.Strategy, rng),
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
	}

	child.MutationLog = append(child.MutationLog, Mutation{
		Type:        MutationCrossover,
		Target:      "all",
		Description: fmt.Sprintf("crossover from %s and %s", v.ID, other.ID),
		Timestamp:   time.Now(),
	})

	return child
}

// IsEvaluated returns true if fitness has been computed.
func (v *AgentVariant) IsEvaluated() bool {
	return v.Fitness != nil
}

// ToJSON serializes the variant.
func (v *AgentVariant) ToJSON() (json.RawMessage, error) {
	return json.Marshal(v)
}

// FromJSON deserializes a variant.
func FromJSON(data json.RawMessage) (*AgentVariant, error) {
	var v AgentVariant
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// ComputeVerifiedUtility calculates the selection criterion from proof certificates.
func (f *VerifiedFitness) ComputeVerifiedUtility(noveltyWeight float64) {
	// Base utility is proof success rate
	utility := f.ProofSuccessRate

	// Bonus for novel capabilities
	novelCapabilities := 0
	for _, cp := range f.CapabilityProofs {
		if cp.IsNovel() {
			novelCapabilities++
		}
	}
	if len(f.CapabilityProofs) > 0 {
		noveltyBonus := float64(novelCapabilities) / float64(len(f.CapabilityProofs))
		utility += noveltyWeight * noveltyBonus
	}

	// Small penalty for high complexity (prefer simpler proofs)
	if f.AvgProofComplexity > 0 {
		complexityPenalty := 0.01 * (f.AvgProofComplexity / 100) // Normalize
		if complexityPenalty > 0.1 {
			complexityPenalty = 0.1 // Cap penalty
		}
		utility -= complexityPenalty
	}

	// Normalize to [0, 1]
	if utility < 0 {
		utility = 0
	}
	if utility > 1 {
		utility = 1
	}

	f.VerifiedUtility = utility
}

// IsBetterThan returns true if this fitness is better than another.
func (f *VerifiedFitness) IsBetterThan(other *VerifiedFitness) bool {
	if other == nil {
		return true
	}
	// Primary criterion: verified utility (not empirical)
	return f.VerifiedUtility > other.VerifiedUtility
}
