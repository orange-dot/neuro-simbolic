package genome

import (
	"encoding/json"
	"math/rand"
)

// RulesGenome represents evolvable rewrite rule configurations.
type RulesGenome struct {
	// RuleSetNames lists which rule sets to enable
	RuleSetNames []string `json:"rule_set_names"`

	// RulePriorities maps rule names to priority adjustments
	RulePriorities map[string]int `json:"rule_priorities"`

	// EnabledCategories specifies which rule categories to use
	EnabledCategories []string `json:"enabled_categories"`

	// MaxRewriteDepth limits recursive rewriting
	MaxRewriteDepth int `json:"max_rewrite_depth"`

	// MaxRewritesPerTerm limits rewrites per term
	MaxRewritesPerTerm int `json:"max_rewrites_per_term"`

	// BidirectionalProbability controls when to apply rules in reverse
	BidirectionalProbability float64 `json:"bidirectional_probability"`
}

// DefaultRulesGenome returns a RulesGenome with sensible defaults.
func DefaultRulesGenome() RulesGenome {
	return RulesGenome{
		RuleSetNames:             []string{"arithmetic", "boolean", "normalize"},
		RulePriorities:           make(map[string]int),
		EnabledCategories:        []string{"simplify", "normalize", "optimize"},
		MaxRewriteDepth:          10,
		MaxRewritesPerTerm:       100,
		BidirectionalProbability: 0.1,
	}
}

// RandomRulesGenome creates a randomized RulesGenome.
func RandomRulesGenome(rng *rand.Rand) RulesGenome {
	allSets := []string{"arithmetic", "boolean", "normalize", "semantic", "temporal", "quantifier"}
	allCategories := []string{"simplify", "expand", "normalize", "optimize", "semantic"}

	// Random subset of rule sets
	numSets := rng.Intn(len(allSets)) + 1
	rng.Shuffle(len(allSets), func(i, j int) { allSets[i], allSets[j] = allSets[j], allSets[i] })
	sets := make([]string, numSets)
	copy(sets, allSets[:numSets])

	// Random subset of categories
	numCats := rng.Intn(len(allCategories)) + 1
	rng.Shuffle(len(allCategories), func(i, j int) { allCategories[i], allCategories[j] = allCategories[j], allCategories[i] })
	cats := make([]string, numCats)
	copy(cats, allCategories[:numCats])

	return RulesGenome{
		RuleSetNames:             sets,
		RulePriorities:           make(map[string]int),
		EnabledCategories:        cats,
		MaxRewriteDepth:          rng.Intn(20) + 1,
		MaxRewritesPerTerm:       rng.Intn(200) + 10,
		BidirectionalProbability: rng.Float64() * 0.5,
	}
}

// Mutate applies random mutations to the genome.
func (g *RulesGenome) Mutate(rng *rand.Rand, rate float64) {
	allSets := []string{"arithmetic", "boolean", "normalize", "semantic", "temporal", "quantifier"}
	allCategories := []string{"simplify", "expand", "normalize", "optimize", "semantic"}

	// Mutate rule sets
	if rng.Float64() < rate && len(g.RuleSetNames) > 0 {
		// Add or remove a rule set
		if rng.Float64() < 0.5 && len(g.RuleSetNames) > 1 {
			// Remove random set
			idx := rng.Intn(len(g.RuleSetNames))
			g.RuleSetNames = append(g.RuleSetNames[:idx], g.RuleSetNames[idx+1:]...)
		} else {
			// Add random set not already present
			for _, s := range allSets {
				found := false
				for _, existing := range g.RuleSetNames {
					if existing == s {
						found = true
						break
					}
				}
				if !found {
					g.RuleSetNames = append(g.RuleSetNames, s)
					break
				}
			}
		}
	}

	// Mutate categories
	if rng.Float64() < rate && len(g.EnabledCategories) > 0 {
		if rng.Float64() < 0.5 && len(g.EnabledCategories) > 1 {
			idx := rng.Intn(len(g.EnabledCategories))
			g.EnabledCategories = append(g.EnabledCategories[:idx], g.EnabledCategories[idx+1:]...)
		} else {
			for _, c := range allCategories {
				found := false
				for _, existing := range g.EnabledCategories {
					if existing == c {
						found = true
						break
					}
				}
				if !found {
					g.EnabledCategories = append(g.EnabledCategories, c)
					break
				}
			}
		}
	}

	if rng.Float64() < rate {
		g.MaxRewriteDepth = clampInt(g.MaxRewriteDepth+rng.Intn(5)-2, 1, 50)
	}
	if rng.Float64() < rate {
		g.MaxRewritesPerTerm = clampInt(g.MaxRewritesPerTerm+rng.Intn(41)-20, 1, 500)
	}
	if rng.Float64() < rate {
		g.BidirectionalProbability = clampFloat(g.BidirectionalProbability+(rng.Float64()-0.5)*0.1, 0, 1)
	}
}

// Crossover creates offspring by combining two parent genomes.
func (g *RulesGenome) Crossover(other *RulesGenome, rng *rand.Rand) RulesGenome {
	// Union of rule sets with random filtering
	setMap := make(map[string]bool)
	for _, s := range g.RuleSetNames {
		if rng.Float64() < 0.7 {
			setMap[s] = true
		}
	}
	for _, s := range other.RuleSetNames {
		if rng.Float64() < 0.7 {
			setMap[s] = true
		}
	}
	sets := make([]string, 0, len(setMap))
	for s := range setMap {
		sets = append(sets, s)
	}
	if len(sets) == 0 {
		sets = []string{"arithmetic"}
	}

	// Union of categories with random filtering
	catMap := make(map[string]bool)
	for _, c := range g.EnabledCategories {
		if rng.Float64() < 0.7 {
			catMap[c] = true
		}
	}
	for _, c := range other.EnabledCategories {
		if rng.Float64() < 0.7 {
			catMap[c] = true
		}
	}
	cats := make([]string, 0, len(catMap))
	for c := range catMap {
		cats = append(cats, c)
	}
	if len(cats) == 0 {
		cats = []string{"simplify"}
	}

	// Merge priorities
	priorities := make(map[string]int)
	for k, v := range g.RulePriorities {
		priorities[k] = v
	}
	for k, v := range other.RulePriorities {
		if existing, ok := priorities[k]; ok {
			priorities[k] = (existing + v) / 2
		} else {
			priorities[k] = v
		}
	}

	child := RulesGenome{
		RuleSetNames:   sets,
		RulePriorities: priorities,
		EnabledCategories: cats,
	}
	if rng.Float64() < 0.5 {
		child.MaxRewriteDepth = g.MaxRewriteDepth
	} else {
		child.MaxRewriteDepth = other.MaxRewriteDepth
	}
	if rng.Float64() < 0.5 {
		child.MaxRewritesPerTerm = g.MaxRewritesPerTerm
	} else {
		child.MaxRewritesPerTerm = other.MaxRewritesPerTerm
	}
	if rng.Float64() < 0.5 {
		child.BidirectionalProbability = g.BidirectionalProbability
	} else {
		child.BidirectionalProbability = other.BidirectionalProbability
	}
	return child
}

// ToJSON serializes the genome.
func (g *RulesGenome) ToJSON() (json.RawMessage, error) {
	return json.Marshal(g)
}

// FromJSON deserializes the genome.
func (g *RulesGenome) FromJSON(data json.RawMessage) error {
	return json.Unmarshal(data, g)
}
