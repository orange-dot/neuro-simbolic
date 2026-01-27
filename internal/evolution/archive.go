package evolution

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// Archive maintains a population of variants using MAP-Elites style niches.
type Archive struct {
	mu sync.RWMutex

	// Population stores all active variants by ID
	Population map[string]*AgentVariant

	// Niches organizes variants by behavioral characteristics
	Niches map[string]*Niche

	// ElitePerNiche is the max variants per niche
	ElitePerNiche int

	// MaxPopulation is the overall population limit
	MaxPopulation int

	// History tracks all variants ever created
	History []*VariantRecord

	// Generation is the current generation
	Generation int

	// BestVariant tracks the all-time best
	BestVariant *AgentVariant

	// Stats tracks archive statistics
	Stats ArchiveStats
}

// Niche represents a behavioral region in the search space.
type Niche struct {
	// ID uniquely identifies the niche
	ID string `json:"id"`

	// Description explains what this niche represents
	Description string `json:"description"`

	// Variants in this niche (sorted by fitness)
	Variants []*AgentVariant `json:"variants"`

	// Centroid is the characteristic behavior center
	Centroid []float64 `json:"centroid,omitempty"`

	// Bounds define the niche boundaries
	Bounds NicheBounds `json:"bounds"`
}

// NicheBounds defines the behavioral boundaries of a niche.
type NicheBounds struct {
	ProofSuccessMin float64 `json:"proof_success_min"`
	ProofSuccessMax float64 `json:"proof_success_max"`
	ComplexityMin   float64 `json:"complexity_min"`
	ComplexityMax   float64 `json:"complexity_max"`
	NoveltyMin      float64 `json:"novelty_min"`
	NoveltyMax      float64 `json:"novelty_max"`
}

// VariantRecord stores historical information about a variant.
type VariantRecord struct {
	ID         string    `json:"id"`
	Generation int       `json:"generation"`
	ParentIDs  []string  `json:"parent_ids"`
	Fitness    float64   `json:"fitness"`
	NicheID    string    `json:"niche_id"`
	CreatedAt  time.Time `json:"created_at"`
	Archived   bool      `json:"archived"`
}

// ArchiveStats tracks population statistics.
type ArchiveStats struct {
	TotalCreated    int       `json:"total_created"`
	TotalArchived   int       `json:"total_archived"`
	TotalDiscarded  int       `json:"total_discarded"`
	AverageFitness  float64   `json:"average_fitness"`
	BestFitness     float64   `json:"best_fitness"`
	NicheCount      int       `json:"niche_count"`
	PopulationSize  int       `json:"population_size"`
	LastUpdated     time.Time `json:"last_updated"`
}

// NewArchive creates a new population archive.
func NewArchive(maxPopulation, elitePerNiche int) *Archive {
	return &Archive{
		Population:    make(map[string]*AgentVariant),
		Niches:        make(map[string]*Niche),
		ElitePerNiche: elitePerNiche,
		MaxPopulation: maxPopulation,
		History:       make([]*VariantRecord, 0),
	}
}

// Add inserts a variant into the archive.
func (a *Archive) Add(v *AgentVariant) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if v.ID == "" {
		return fmt.Errorf("variant has no ID")
	}

	// Determine niche
	nicheID := a.computeNicheID(v)
	niche, exists := a.Niches[nicheID]
	if !exists {
		niche = a.createNiche(nicheID, v)
		a.Niches[nicheID] = niche
	}

	// Try to add to niche
	added := a.addToNiche(niche, v)

	// Record in history
	record := &VariantRecord{
		ID:         v.ID,
		Generation: v.Generation,
		ParentIDs:  v.ParentIDs,
		NicheID:    nicheID,
		CreatedAt:  time.Now(),
		Archived:   added,
	}
	if v.Fitness != nil {
		record.Fitness = v.Fitness.VerifiedUtility
	}
	a.History = append(a.History, record)

	if added {
		a.Population[v.ID] = v
		a.Stats.TotalArchived++

		// Update best
		if a.BestVariant == nil || (v.Fitness != nil && v.Fitness.IsBetterThan(a.BestVariant.Fitness)) {
			a.BestVariant = v
			a.Stats.BestFitness = v.Fitness.VerifiedUtility
		}
	} else {
		a.Stats.TotalDiscarded++
	}

	a.Stats.TotalCreated++
	a.Stats.NicheCount = len(a.Niches)
	a.Stats.PopulationSize = len(a.Population)
	a.updateAverageFitness()
	a.Stats.LastUpdated = time.Now()

	// Enforce population limit
	a.enforcePopulationLimit()

	return nil
}

func (a *Archive) computeNicheID(v *AgentVariant) string {
	// Compute niche based on behavioral characteristics
	if v.Fitness == nil {
		return "unevaluated"
	}

	// Discretize fitness dimensions into grid cells
	successBucket := int(v.Fitness.ProofSuccessRate * 10) // 0-10
	complexityBucket := int(math.Min(v.Fitness.AvgProofComplexity/50, 10))
	noveltyBucket := int(v.Fitness.NoveltyScore * 5) // 0-5

	return fmt.Sprintf("s%d_c%d_n%d", successBucket, complexityBucket, noveltyBucket)
}

func (a *Archive) createNiche(id string, exemplar *AgentVariant) *Niche {
	niche := &Niche{
		ID:          id,
		Description: fmt.Sprintf("Niche %s", id),
		Variants:    make([]*AgentVariant, 0, a.ElitePerNiche),
	}

	// Set bounds based on exemplar
	if exemplar.Fitness != nil {
		f := exemplar.Fitness
		niche.Bounds = NicheBounds{
			ProofSuccessMin: math.Max(0, f.ProofSuccessRate-0.1),
			ProofSuccessMax: math.Min(1, f.ProofSuccessRate+0.1),
			ComplexityMin:   math.Max(0, f.AvgProofComplexity-25),
			ComplexityMax:   f.AvgProofComplexity + 25,
			NoveltyMin:      math.Max(0, f.NoveltyScore-0.1),
			NoveltyMax:      math.Min(1, f.NoveltyScore+0.1),
		}
	}

	return niche
}

func (a *Archive) addToNiche(niche *Niche, v *AgentVariant) bool {
	// Always add if niche isn't full
	if len(niche.Variants) < a.ElitePerNiche {
		niche.Variants = append(niche.Variants, v)
		a.sortNicheVariants(niche)
		return true
	}

	// Check if better than worst in niche
	worst := niche.Variants[len(niche.Variants)-1]
	if v.Fitness != nil && v.Fitness.IsBetterThan(worst.Fitness) {
		// Replace worst
		delete(a.Population, worst.ID)
		niche.Variants[len(niche.Variants)-1] = v
		a.sortNicheVariants(niche)
		return true
	}

	return false
}

func (a *Archive) sortNicheVariants(niche *Niche) {
	sort.Slice(niche.Variants, func(i, j int) bool {
		fi, fj := niche.Variants[i].Fitness, niche.Variants[j].Fitness
		if fi == nil && fj == nil {
			return false
		}
		if fi == nil {
			return false
		}
		if fj == nil {
			return true
		}
		return fi.VerifiedUtility > fj.VerifiedUtility
	})
}

func (a *Archive) updateAverageFitness() {
	if len(a.Population) == 0 {
		a.Stats.AverageFitness = 0
		return
	}

	total := 0.0
	count := 0
	for _, v := range a.Population {
		if v.Fitness != nil {
			total += v.Fitness.VerifiedUtility
			count++
		}
	}
	if count > 0 {
		a.Stats.AverageFitness = total / float64(count)
	}
}

func (a *Archive) enforcePopulationLimit() {
	if len(a.Population) <= a.MaxPopulation {
		return
	}

	// Remove worst variants from each niche proportionally
	toRemove := len(a.Population) - a.MaxPopulation
	removed := 0

	for removed < toRemove {
		// Find niche with most variants
		var maxNiche *Niche
		maxCount := 0
		for _, niche := range a.Niches {
			if len(niche.Variants) > maxCount {
				maxCount = len(niche.Variants)
				maxNiche = niche
			}
		}

		if maxNiche == nil || len(maxNiche.Variants) <= 1 {
			break
		}

		// Remove worst from this niche
		worst := maxNiche.Variants[len(maxNiche.Variants)-1]
		maxNiche.Variants = maxNiche.Variants[:len(maxNiche.Variants)-1]
		delete(a.Population, worst.ID)
		removed++
	}
}

// Get retrieves a variant by ID.
func (a *Archive) Get(id string) *AgentVariant {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Population[id]
}

// GetAll returns all variants in the archive.
func (a *Archive) GetAll() []*AgentVariant {
	a.mu.RLock()
	defer a.mu.RUnlock()

	variants := make([]*AgentVariant, 0, len(a.Population))
	for _, v := range a.Population {
		variants = append(variants, v)
	}
	return variants
}

// GetElites returns the top n variants by verified utility.
func (a *Archive) GetElites(n int) []*AgentVariant {
	a.mu.RLock()
	defer a.mu.RUnlock()

	variants := a.GetAll()
	sort.Slice(variants, func(i, j int) bool {
		fi, fj := variants[i].Fitness, variants[j].Fitness
		if fi == nil && fj == nil {
			return false
		}
		if fi == nil {
			return false
		}
		if fj == nil {
			return true
		}
		return fi.VerifiedUtility > fj.VerifiedUtility
	})

	if len(variants) > n {
		variants = variants[:n]
	}
	return variants
}

// GetByNiche returns variants in a specific niche.
func (a *Archive) GetByNiche(nicheID string) []*AgentVariant {
	a.mu.RLock()
	defer a.mu.RUnlock()

	niche, exists := a.Niches[nicheID]
	if !exists {
		return nil
	}

	result := make([]*AgentVariant, len(niche.Variants))
	copy(result, niche.Variants)
	return result
}

// GetNiches returns all niche IDs.
func (a *Archive) GetNiches() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	ids := make([]string, 0, len(a.Niches))
	for id := range a.Niches {
		ids = append(ids, id)
	}
	return ids
}

// NextGeneration advances the generation counter.
func (a *Archive) NextGeneration() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Generation++
}

// GetGeneration returns the current generation.
func (a *Archive) GetGeneration() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Generation
}

// GetStats returns archive statistics.
func (a *Archive) GetStats() ArchiveStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Stats
}

// ToJSON serializes the archive.
func (a *Archive) ToJSON() (json.RawMessage, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return json.Marshal(struct {
		Population    map[string]*AgentVariant `json:"population"`
		Generation    int                      `json:"generation"`
		BestVariantID string                   `json:"best_variant_id,omitempty"`
		Stats         ArchiveStats             `json:"stats"`
	}{
		Population:    a.Population,
		Generation:    a.Generation,
		BestVariantID: func() string { if a.BestVariant != nil { return a.BestVariant.ID }; return "" }(),
		Stats:         a.Stats,
	})
}
