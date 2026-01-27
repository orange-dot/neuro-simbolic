package evolution

import (
	"math"
	"math/rand"
	"sort"
)

// SelectionStrategy defines how parents are selected for reproduction.
type SelectionStrategy interface {
	Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant
}

// TournamentSelection selects variants via tournament competition.
type TournamentSelection struct {
	TournamentSize int
}

// NewTournamentSelection creates a tournament selector.
func NewTournamentSelection(size int) *TournamentSelection {
	if size < 2 {
		size = 2
	}
	return &TournamentSelection{TournamentSize: size}
}

// Select picks count variants using tournament selection.
func (t *TournamentSelection) Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant {
	if len(population) == 0 || count <= 0 {
		return nil
	}

	selected := make([]*AgentVariant, 0, count)
	for i := 0; i < count; i++ {
		winner := t.runTournament(population, rng)
		if winner != nil {
			selected = append(selected, winner)
		}
	}
	return selected
}

func (t *TournamentSelection) runTournament(population []*AgentVariant, rng *rand.Rand) *AgentVariant {
	tournamentSize := t.TournamentSize
	if tournamentSize > len(population) {
		tournamentSize = len(population)
	}

	// Pick random contestants
	contestants := make([]*AgentVariant, tournamentSize)
	indices := rng.Perm(len(population))[:tournamentSize]
	for i, idx := range indices {
		contestants[i] = population[idx]
	}

	// Find best by verified utility
	var best *AgentVariant
	bestFitness := -1.0
	for _, c := range contestants {
		fitness := 0.0
		if c.Fitness != nil {
			fitness = c.Fitness.VerifiedUtility
		}
		if fitness > bestFitness {
			bestFitness = fitness
			best = c
		}
	}
	return best
}

// NoveltySelection selects variants based on behavioral novelty.
type NoveltySelection struct {
	K              int // Number of nearest neighbors for novelty
	NoveltyArchive []*AgentVariant
}

// NewNoveltySelection creates a novelty-based selector.
func NewNoveltySelection(k int) *NoveltySelection {
	if k < 1 {
		k = 15
	}
	return &NoveltySelection{
		K:              k,
		NoveltyArchive: make([]*AgentVariant, 0),
	}
}

// Select picks count variants with highest novelty scores.
func (n *NoveltySelection) Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant {
	if len(population) == 0 || count <= 0 {
		return nil
	}

	// Compute novelty for each variant
	noveltyScores := make([]float64, len(population))
	for i, v := range population {
		noveltyScores[i] = n.computeNovelty(v, population)
	}

	// Sort by novelty (descending)
	indices := make([]int, len(population))
	for i := range indices {
		indices[i] = i
	}
	sort.Slice(indices, func(i, j int) bool {
		return noveltyScores[indices[i]] > noveltyScores[indices[j]]
	})

	// Select top count
	if count > len(population) {
		count = len(population)
	}
	selected := make([]*AgentVariant, count)
	for i := 0; i < count; i++ {
		selected[i] = population[indices[i]]
	}
	return selected
}

// ComputeNovelty calculates behavioral novelty for a variant relative to a population.
// Returns the average distance to K nearest neighbors in behavior space.
func (n *NoveltySelection) ComputeNovelty(v *AgentVariant, population []*AgentVariant) float64 {
	return n.computeNovelty(v, population)
}

func (n *NoveltySelection) computeNovelty(v *AgentVariant, population []*AgentVariant) float64 {
	// Get behavior descriptor
	behavior := n.getBehavior(v)

	// Combine population and archive for comparison
	allVariants := append(population, n.NoveltyArchive...)

	// Compute distances to all other variants
	distances := make([]float64, 0, len(allVariants))
	for _, other := range allVariants {
		if other.ID != v.ID {
			otherBehavior := n.getBehavior(other)
			dist := euclideanDistance(behavior, otherBehavior)
			distances = append(distances, dist)
		}
	}

	if len(distances) == 0 {
		return 0
	}

	// Sort distances
	sort.Float64s(distances)

	// Novelty is average distance to k nearest neighbors
	k := n.K
	if k > len(distances) {
		k = len(distances)
	}
	sum := 0.0
	for i := 0; i < k; i++ {
		sum += distances[i]
	}
	return sum / float64(k)
}

func (n *NoveltySelection) getBehavior(v *AgentVariant) []float64 {
	// Behavior descriptor based on fitness and genome characteristics
	// Note: We use EmpiricalScore instead of NoveltyScore to avoid circular dependency
	// (NoveltyScore depends on behavioral comparison which depends on this function)
	behavior := make([]float64, 5)

	if v.Fitness != nil {
		behavior[0] = v.Fitness.ProofSuccessRate
		behavior[1] = v.Fitness.AvgProofComplexity / 100.0 // Normalize
		behavior[2] = v.Fitness.EmpiricalScore             // Use EmpiricalScore (not NoveltyScore)
	}

	// Genome characteristics
	behavior[3] = v.Strategy.ExplorationRate
	behavior[4] = float64(len(v.RuleSets.EnabledCategories)) / 5.0 // Normalize

	return behavior
}

// AddToArchive adds high-novelty variants to the archive.
func (n *NoveltySelection) AddToArchive(v *AgentVariant, threshold float64, population []*AgentVariant) {
	novelty := n.computeNovelty(v, population)
	if novelty >= threshold {
		n.NoveltyArchive = append(n.NoveltyArchive, v)
	}
}

// MAPElitesSelection selects from niches to maintain diversity.
type MAPElitesSelection struct {
	archive *Archive
}

// NewMAPElitesSelection creates a MAP-Elites based selector.
func NewMAPElitesSelection(archive *Archive) *MAPElitesSelection {
	return &MAPElitesSelection{archive: archive}
}

// Select picks variants from different niches.
func (m *MAPElitesSelection) Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant {
	if m.archive == nil || count <= 0 {
		return nil
	}

	niches := m.archive.GetNiches()
	if len(niches) == 0 {
		return nil
	}

	selected := make([]*AgentVariant, 0, count)

	// Round-robin selection from niches
	nicheIdx := 0
	for len(selected) < count {
		niche := niches[nicheIdx%len(niches)]
		variants := m.archive.GetByNiche(niche)
		if len(variants) > 0 {
			// Pick random from niche with fitness-weighted probability
			idx := rng.Intn(len(variants))
			selected = append(selected, variants[idx])
		}
		nicheIdx++

		// Prevent infinite loop if no variants available
		if nicheIdx >= len(niches)*2 && len(selected) == 0 {
			break
		}
	}

	return selected
}

// ElitistSelection preserves top performers.
type ElitistSelection struct {
	EliteRatio float64
}

// NewElitistSelection creates an elitist selector.
func NewElitistSelection(ratio float64) *ElitistSelection {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return &ElitistSelection{EliteRatio: ratio}
}

// Select picks the top count variants by fitness.
func (e *ElitistSelection) Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant {
	if len(population) == 0 || count <= 0 {
		return nil
	}

	// Sort by verified utility (descending)
	sorted := make([]*AgentVariant, len(population))
	copy(sorted, population)
	sort.Slice(sorted, func(i, j int) bool {
		fi := 0.0
		fj := 0.0
		if sorted[i].Fitness != nil {
			fi = sorted[i].Fitness.VerifiedUtility
		}
		if sorted[j].Fitness != nil {
			fj = sorted[j].Fitness.VerifiedUtility
		}
		return fi > fj
	})

	if count > len(sorted) {
		count = len(sorted)
	}
	return sorted[:count]
}

// CombinedSelection combines multiple selection strategies.
type CombinedSelection struct {
	Strategies []SelectionStrategy
	Weights    []float64
}

// NewCombinedSelection creates a combined selector.
func NewCombinedSelection(strategies []SelectionStrategy, weights []float64) *CombinedSelection {
	if len(weights) != len(strategies) {
		// Equal weights if not specified
		weights = make([]float64, len(strategies))
		for i := range weights {
			weights[i] = 1.0 / float64(len(strategies))
		}
	}
	return &CombinedSelection{
		Strategies: strategies,
		Weights:    weights,
	}
}

// Select picks variants using weighted combination of strategies.
func (c *CombinedSelection) Select(population []*AgentVariant, count int, rng *rand.Rand) []*AgentVariant {
	if len(c.Strategies) == 0 || count <= 0 {
		return nil
	}

	selected := make([]*AgentVariant, 0, count)

	// Distribute count among strategies by weight
	totalWeight := 0.0
	for _, w := range c.Weights {
		totalWeight += w
	}

	remaining := count
	for i, strategy := range c.Strategies {
		// Number to select from this strategy
		n := int(float64(count) * c.Weights[i] / totalWeight)
		if i == len(c.Strategies)-1 {
			n = remaining // Last strategy gets the rest
		}
		if n > remaining {
			n = remaining
		}

		picked := strategy.Select(population, n, rng)
		selected = append(selected, picked...)
		remaining -= len(picked)

		if remaining <= 0 {
			break
		}
	}

	return selected
}

func euclideanDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.MaxFloat64
	}
	sum := 0.0
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}
