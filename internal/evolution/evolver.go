package evolution

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/neurosymbolic/validator/internal/verify"
)

// Evolver implements the main evolutionary loop with formal verification.
type Evolver struct {
	// Archive stores the population
	Archive *Archive

	// Evaluator computes verified fitness
	Evaluator *FitnessEvaluator

	// Selection strategy
	Selection SelectionStrategy

	// NoveltySelector is used for computing behavioral novelty scores
	// This is separate from Selection to allow novelty computation regardless
	// of the main selection strategy
	NoveltySelector *NoveltySelection

	// Mutation operator
	Mutation *MutationOperator

	// Crossover operator
	Crossover *CrossoverOperator

	// AntiHack checker
	AntiHack *verify.AntiHackChecker

	// Config controls evolution behavior
	Config EvolverConfig

	// rng is the random number generator
	rng *rand.Rand

	// Stats tracks evolution statistics
	Stats EvolverStats

	// mu protects concurrent access
	mu sync.RWMutex

	// stopCh signals shutdown
	stopCh chan struct{}

	// callbacks for events
	OnGeneration   func(gen int, stats EvolverStats)
	OnNewBest      func(variant *AgentVariant)
	OnVariantBlock func(variant *AgentVariant, reason string)
}

// EvolverConfig controls evolution parameters.
type EvolverConfig struct {
	// PopulationSize is the target population size
	PopulationSize int

	// MaxGenerations is the maximum generations to run
	MaxGenerations int

	// MutationRate is the base mutation rate
	MutationRate float64

	// CrossoverRate is the probability of crossover
	CrossoverRate float64

	// EliteCount is how many elites to preserve
	EliteCount int

	// TournamentSize for selection
	TournamentSize int

	// NoveltyK is the K for K-nearest neighbors in novelty computation
	NoveltyK int

	// TournamentWeight is the weight for tournament selection in combined mode (0-1)
	TournamentWeight float64

	// NoveltyWeight is the weight for novelty selection in combined mode (0-1)
	NoveltyWeight float64

	// StagnationLimit triggers adaptation
	StagnationLimit int

	// ParallelEvaluations enables concurrent fitness evaluation
	ParallelEvaluations int

	// Timeout for the entire evolution run
	Timeout time.Duration

	// EvaluationTimeout for a single variant
	EvaluationTimeout time.Duration

	// SeedVariants are initial variants to include
	SeedVariants []*AgentVariant

	// RequireNovelCapability requires variants prove something parents couldn't
	RequireNovelCapability bool
}

// DefaultEvolverConfig returns sensible defaults.
func DefaultEvolverConfig() EvolverConfig {
	return EvolverConfig{
		PopulationSize:         50,
		MaxGenerations:         100,
		MutationRate:           0.1,
		CrossoverRate:          0.7,
		EliteCount:             5,
		TournamentSize:         3,
		NoveltyK:               15,
		TournamentWeight:       0.7,
		NoveltyWeight:          0.3,
		StagnationLimit:        10,
		ParallelEvaluations:    4,
		Timeout:                24 * time.Hour,
		EvaluationTimeout:      10 * time.Minute,
		RequireNovelCapability: true,
	}
}

// EvolverStats tracks evolution statistics.
type EvolverStats struct {
	Generation         int
	TotalVariants      int
	TotalEvaluations   int
	SuccessfulProofs   int
	BlockedVariants    int
	NovelCapabilities  int
	BestFitness        float64
	AverageFitness     float64
	StagnationCount    int
	TotalDuration      time.Duration
	LastGenerationTime time.Duration
	UniqueNiches       int
}

// GenerationSnapshot captures per-generation metrics for visualization.
type GenerationSnapshot struct {
	Generation       int     `json:"generation"`
	BestFitness      float64 `json:"best_fitness"`
	AvgFitness       float64 `json:"avg_fitness"`
	SuccessfulProofs int     `json:"successful_proofs"`
	BlockedVariants  int     `json:"blocked_variants"`
	NovelCapabilities int    `json:"novel_capabilities"`
	UniqueNiches     int     `json:"unique_niches"`
	PopulationSize   int     `json:"population_size"`
}

// SnapshotFromStats creates a GenerationSnapshot from EvolverStats.
func SnapshotFromStats(stats EvolverStats, popSize int) GenerationSnapshot {
	return GenerationSnapshot{
		Generation:       stats.Generation,
		BestFitness:      stats.BestFitness,
		AvgFitness:       stats.AverageFitness,
		SuccessfulProofs: stats.SuccessfulProofs,
		BlockedVariants:  stats.BlockedVariants,
		NovelCapabilities: stats.NovelCapabilities,
		UniqueNiches:     stats.UniqueNiches,
		PopulationSize:   popSize,
	}
}

// NewEvolver creates a new evolver instance.
func NewEvolver(evaluator *FitnessEvaluator, config EvolverConfig) *Evolver {
	seed := time.Now().UnixNano()

	// Create novelty selector (used for behavioral novelty computation)
	noveltySelector := NewNoveltySelection(config.NoveltyK)

	// Create combined selection strategy (tournament + novelty)
	tournamentSelector := NewTournamentSelection(config.TournamentSize)
	combinedSelection := NewCombinedSelection(
		[]SelectionStrategy{tournamentSelector, noveltySelector},
		[]float64{config.TournamentWeight, config.NoveltyWeight},
	)

	e := &Evolver{
		Archive:         NewArchive(config.PopulationSize*2, 5),
		Evaluator:       evaluator,
		Selection:       combinedSelection,
		NoveltySelector: noveltySelector,
		Mutation:        NewMutationOperator(seed),
		Crossover:       NewCrossoverOperator(seed + 1),
		AntiHack:        verify.DefaultAntiHackChecker(),
		Config:          config,
		rng:             rand.New(rand.NewSource(seed + 2)),
		stopCh:          make(chan struct{}),
	}
	e.Mutation.DefaultRate = config.MutationRate
	e.Crossover.CrossoverRate = config.CrossoverRate
	e.AntiHack.RequireNovelCapability = config.RequireNovelCapability
	return e
}

// Run executes the evolutionary loop.
func (e *Evolver) Run(ctx context.Context) error {
	startTime := time.Now()

	// Create context with timeout
	runCtx, cancel := context.WithTimeout(ctx, e.Config.Timeout)
	defer cancel()

	// Initialize population
	if err := e.initializePopulation(runCtx); err != nil {
		return fmt.Errorf("initialization failed: %w", err)
	}

	// Main evolutionary loop
	for gen := 0; gen < e.Config.MaxGenerations; gen++ {
		select {
		case <-runCtx.Done():
			return runCtx.Err()
		case <-e.stopCh:
			return nil
		default:
		}

		genStart := time.Now()

		// Run one generation
		if err := e.runGeneration(runCtx, gen); err != nil {
			return fmt.Errorf("generation %d failed: %w", gen, err)
		}

		// Update stats
		e.mu.Lock()
		e.Stats.Generation = gen
		e.Stats.LastGenerationTime = time.Since(genStart)
		e.Stats.TotalDuration = time.Since(startTime)
		e.Stats.UniqueNiches = len(e.Archive.GetNiches())
		stats := e.Stats
		e.mu.Unlock()

		// Callback
		if e.OnGeneration != nil {
			e.OnGeneration(gen, stats)
		}

		// Check convergence
		if e.checkConvergence() {
			break
		}
	}

	return nil
}

func (e *Evolver) initializePopulation(ctx context.Context) error {
	initial := make([]*AgentVariant, 0, e.Config.PopulationSize)
	// Add seed variants
	for _, sv := range e.Config.SeedVariants {
		initial = append(initial, sv)
	}

	// Generate random variants to fill population
	needed := e.Config.PopulationSize - len(initial)
	for i := 0; i < needed; i++ {
		id := fmt.Sprintf("gen0_var%d", i)
		variant := e.Mutation.RandomVariant(id, 0)
		initial = append(initial, variant)
	}

	// Evaluate initial population
	evaluated, err := e.evaluatePopulation(ctx, initial)
	if err != nil {
		return err
	}

	for _, v := range evaluated {
		if err := e.Archive.Add(v); err != nil {
			return err
		}
	}
	return nil
}

func (e *Evolver) runGeneration(ctx context.Context, gen int) error {
	genStart := time.Now()

	// Get current population
	population := e.Archive.GetAll()
	if len(population) == 0 {
		return fmt.Errorf("empty population")
	}

	// Select elites
	elites := e.Archive.GetElites(e.Config.EliteCount)

	// Select parents for breeding
	parents := e.Selection.Select(population, e.Config.PopulationSize, e.rng)
	if len(parents) == 0 {
		parents = population
	}

	// Create offspring
	offspring := make([]*AgentVariant, 0, e.Config.PopulationSize)

	// Preserve elites
	for _, elite := range elites {
		clone := elite.Clone()
		clone.ID = fmt.Sprintf("gen%d_elite_%s", gen+1, elite.ID)
		clone.Generation = gen + 1
		offspring = append(offspring, clone)
	}

	// Generate offspring via crossover and mutation
	for len(offspring) < e.Config.PopulationSize {
		// Select two parents
		p1 := parents[e.rng.Intn(len(parents))]
		p2 := parents[e.rng.Intn(len(parents))]

		// Create child
		childID := fmt.Sprintf("gen%d_var%d", gen+1, len(offspring))
		child := e.Crossover.Crossover(p1, p2, childID, gen+1)

		// Apply mutation
		fitness := 0.0
		if p1.Fitness != nil {
			fitness = p1.Fitness.VerifiedUtility
		}
		mutationRate := e.Mutation.AdaptiveRate(fitness, gen, e.Stats.StagnationCount)
		child = e.Mutation.Mutate(child, mutationRate)

		offspring = append(offspring, child)
	}

	// Evaluate offspring
	evaluated, err := e.evaluatePopulation(ctx, offspring)
	if err != nil {
		return err
	}

	// Add offspring to archive (archive handles selection)
	for _, child := range evaluated {
		if err := e.Archive.Add(child); err != nil {
			return err
		}
	}

	// Advance generation
	e.Archive.NextGeneration()

	// Update stats
	e.mu.Lock()
	e.Stats.TotalVariants += len(evaluated)
	e.Stats.LastGenerationTime = time.Since(genStart)
	e.mu.Unlock()

	return nil
}

func (e *Evolver) evaluatePopulation(ctx context.Context, variants []*AgentVariant) ([]*AgentVariant, error) {
	// Channel for parallel evaluation
	evalCh := make(chan *AgentVariant, len(variants))
	resultCh := make(chan evaluationResult, len(variants))

	// Queue all variants
	for _, v := range variants {
		evalCh <- v
	}
	close(evalCh)

	// Start worker goroutines
	var wg sync.WaitGroup
	numWorkers := e.Config.ParallelEvaluations
	if numWorkers <= 0 {
		numWorkers = 1
	}
	if numWorkers > len(variants) {
		numWorkers = len(variants)
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range evalCh {
				result := e.evaluateVariant(ctx, v)
				resultCh <- result
			}
		}()
	}

	// Wait for completion in separate goroutine
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Collect results
	allowed := make([]*AgentVariant, 0, len(variants))
	evaluated := make([]*AgentVariant, 0, len(variants))
	var lastBest *AgentVariant
	for result := range resultCh {
		if result.err != nil {
			continue // Log but don't fail
		}

		v := result.variant
		v.Fitness = result.fitness
		evaluated = append(evaluated, v) // Track for behavioral novelty computation

		// Anti-hack check
		hackInput := &verify.AntiHackInput{
			FormalSuccess:        len(result.fitness.SuccessProofs),
			FormalSuccessRate:    result.fitness.ProofSuccessRate,
			EmpiricalScore:       result.fitness.EmpiricalScore,
			TotalSpecs:           len(e.Evaluator.SpecSuite),
			AvgProofComplexity:   result.fitness.AvgProofComplexity,
			NovelCapabilityCount: len(result.fitness.CapabilityProofs),
			NoveltyScore:         result.fitness.NoveltyScore,
			ProofNoveltyScore:    result.fitness.ProofNoveltyScore,
			Generation:           v.Generation,
		}

		// Count trivial proofs
		trivialCount := 0
		for _, cert := range result.fitness.SuccessProofs {
			if cert.Complexity < e.AntiHack.MinProofComplexity {
				trivialCount++
			}
		}
		hackInput.TrivialProofCount = trivialCount

		hackResult := e.AntiHack.CheckVariant(v.ID, hackInput)
		if hackResult.Blocked {
			if v.Metadata == nil {
				v.Metadata = make(map[string]interface{})
			}
			v.Metadata["blocked"] = true
			v.Metadata["block_reason"] = hackResult.Reason
			e.mu.Lock()
			e.Stats.BlockedVariants++
			e.mu.Unlock()
			if e.OnVariantBlock != nil {
				e.OnVariantBlock(v, hackResult.Reason)
			}
			continue
		}
		allowed = append(allowed, v)

		// Update stats
		e.mu.Lock()
		e.Stats.TotalEvaluations++
		e.Stats.SuccessfulProofs += len(result.fitness.SuccessProofs)
		e.Stats.NovelCapabilities += len(result.fitness.CapabilityProofs)
		if result.fitness.VerifiedUtility > e.Stats.BestFitness {
			e.Stats.BestFitness = result.fitness.VerifiedUtility
			lastBest = v
		}
		e.mu.Unlock()

		// Register certificates for novelty comparison
		e.Evaluator.RegisterParentCertificates(v.ID, result.fitness.SuccessProofs)
	}

	// Notify of new best
	if lastBest != nil && e.OnNewBest != nil {
		e.OnNewBest(lastBest)
	}

	// Compute behavioral novelty scores for all evaluated variants
	// This uses the NoveltySelector to compute k-NN distance in behavior space
	if e.NoveltySelector != nil && len(evaluated) > 0 {
		population := e.Archive.GetAll()
		allVariants := append(population, evaluated...)
		for _, v := range evaluated {
			if v.Fitness != nil {
				v.Fitness.BehavioralNoveltyScore = e.NoveltySelector.ComputeNovelty(v, allVariants)
			}
		}
	}

	return allowed, nil
}

type evaluationResult struct {
	variant *AgentVariant
	fitness *VerifiedFitness
	err     error
}

func (e *Evolver) evaluateVariant(ctx context.Context, v *AgentVariant) evaluationResult {
	evalCtx, cancel := context.WithTimeout(ctx, e.Config.EvaluationTimeout)
	defer cancel()

	fitness, err := e.Evaluator.Evaluate(evalCtx, v)
	return evaluationResult{
		variant: v,
		fitness: fitness,
		err:     err,
	}
}

func (e *Evolver) checkConvergence() bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check for stagnation
	stats := e.Archive.GetStats()
	if stats.BestFitness <= e.Stats.BestFitness {
		e.Stats.StagnationCount++
	} else {
		e.Stats.StagnationCount = 0
		e.Stats.BestFitness = stats.BestFitness
	}

	// Check stagnation limit
	if e.Stats.StagnationCount >= e.Config.StagnationLimit {
		// Could trigger restart or other adaptation
		return false // Continue but with adapted parameters
	}

	// Perfect fitness
	if e.Stats.BestFitness >= 1.0 {
		return true
	}

	return false
}

// Stop signals the evolver to stop.
func (e *Evolver) Stop() {
	close(e.stopCh)
}

// GetStats returns current statistics.
func (e *Evolver) GetStats() EvolverStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Stats
}

// GetBest returns the best variant found.
func (e *Evolver) GetBest() *AgentVariant {
	return e.Archive.BestVariant
}

// GetPopulation returns all variants in the archive.
func (e *Evolver) GetPopulation() []*AgentVariant {
	return e.Archive.GetAll()
}

// SetSelectionStrategy changes the selection strategy.
func (e *Evolver) SetSelectionStrategy(s SelectionStrategy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Selection = s
}

// InjectVariant adds a variant to the population.
func (e *Evolver) InjectVariant(v *AgentVariant) error {
	return e.Archive.Add(v)
}
