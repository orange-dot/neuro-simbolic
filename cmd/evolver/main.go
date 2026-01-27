// Package main provides the CLI entry point for the evolutionary self-improvement system.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/neurosymbolic/validator/internal/evolution"
	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/pipeline"
	"github.com/neurosymbolic/validator/internal/verify"
)

func main() {
	var (
		specDir      = flag.String("specs", "", "Directory containing spec JSON files (required)")
		leanDir      = flag.String("lean-dir", "./validation", "Path to Lean project directory")
		storeDir     = flag.String("store-dir", "./artifacts", "Path to artifact store directory")
		generations  = flag.Int("generations", 100, "Maximum generations to run")
		popSize      = flag.Int("pop-size", 50, "Population size")
		mutationRate = flag.Float64("mutation-rate", 0.1, "Base mutation rate")
		crossoverRate = flag.Float64("crossover-rate", 0.7, "Crossover probability")
		eliteCount   = flag.Int("elites", 5, "Number of elites to preserve")
		parallel     = flag.Int("parallel", 4, "Parallel evaluations")
		timeout      = flag.Duration("timeout", 24*time.Hour, "Total evolution timeout")
		evalTimeout  = flag.Duration("eval-timeout", 10*time.Minute, "Per-variant evaluation timeout")
		simulate     = flag.Bool("simulate", false, "Run in simulation mode (no real Lean verification)")
		verbose      = flag.Bool("v", false, "Verbose output")
		outputFile   = flag.String("output", "", "Output file for final results (JSON)")
		seed         = flag.Int64("seed", 0, "Random seed (0 = use current time)")
		visualize    = flag.Bool("visualize", false, "Run with live TUI dashboard")
	)
	flag.Parse()

	// History for visualization
	var history []evolution.GenerationSnapshot
	_ = visualize // Will be used for live mode

	if *specDir == "" {
		fmt.Fprintln(os.Stderr, "error: -specs flag is required")
		flag.Usage()
		os.Exit(1)
	}

	// Load specs
	specs, err := loadSpecs(*specDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: loading specs: %v\n", err)
		os.Exit(1)
	}

	if len(specs) == 0 {
		fmt.Fprintln(os.Stderr, "error: no specs found in directory")
		os.Exit(1)
	}

	fmt.Printf("Loaded %d specifications\n", len(specs))

	// Create validator
	var validator evolution.Validator
	if *simulate {
		fmt.Println("Running in SIMULATION mode (no real Lean verification)")
		validator = NewSimulationValidator(*seed)
	} else {
		fmt.Println("Running with REAL Lean verification")
		orch, err := pipeline.NewOrchestrator(pipeline.Config{
			LeanProjectDir: *leanDir,
			StoreDir:       *storeDir,
			Timeout:        *evalTimeout,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: creating orchestrator: %v\n", err)
			os.Exit(1)
		}
		validator = &PipelineValidator{Orchestrator: orch}
	}

	// Create fitness evaluator
	evaluator := evolution.NewFitnessEvaluator(validator, specs)
	evaluator.Timeout = *evalTimeout

	// Create evolver config
	cfg := evolution.EvolverConfig{
		PopulationSize:         *popSize,
		MaxGenerations:         *generations,
		MutationRate:           *mutationRate,
		CrossoverRate:          *crossoverRate,
		EliteCount:             *eliteCount,
		TournamentSize:         3,
		StagnationLimit:        20,
		ParallelEvaluations:    *parallel,
		Timeout:                *timeout,
		EvaluationTimeout:      *evalTimeout,
		RequireNovelCapability: true,
	}

	// Create evolver
	evolver := evolution.NewEvolver(evaluator, cfg)

	// Set up callbacks
	evolver.OnGeneration = func(gen int, stats evolution.EvolverStats) {
		// Record history snapshot
		snapshot := evolution.SnapshotFromStats(stats, len(evolver.GetPopulation()))
		history = append(history, snapshot)

		// Print generation stats (unless in visualize mode)
		if !*visualize {
			fmt.Printf("\n=== Generation %d ===\n", gen)
			fmt.Printf("  Best fitness:     %.4f\n", stats.BestFitness)
			fmt.Printf("  Avg fitness:      %.4f\n", stats.AverageFitness)
			fmt.Printf("  Successful proofs: %d\n", stats.SuccessfulProofs)
			fmt.Printf("  Novel capabilities: %d\n", stats.NovelCapabilities)
			fmt.Printf("  Blocked variants:  %d\n", stats.BlockedVariants)
			fmt.Printf("  Unique niches:    %d\n", stats.UniqueNiches)
			fmt.Printf("  Stagnation:       %d/%d\n", stats.StagnationCount, cfg.StagnationLimit)
			fmt.Printf("  Gen time:         %v\n", stats.LastGenerationTime)
			fmt.Printf("  Total time:       %v\n", stats.TotalDuration)
		}
	}

	evolver.OnNewBest = func(variant *evolution.AgentVariant) {
		if *verbose {
			fmt.Printf("\n*** New best variant: %s (fitness: %.4f) ***\n", variant.ID, variant.Fitness.VerifiedUtility)
		}
	}

	evolver.OnVariantBlock = func(variant *evolution.AgentVariant, reason string) {
		if *verbose {
			fmt.Printf("  [BLOCKED] %s: %s\n", variant.ID, reason)
		}
	}

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Live dashboard setup
	var dashboard *LiveDashboard
	if *visualize {
		var err error
		dashboard, err = NewLiveDashboard()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: creating dashboard: %v\n", err)
			os.Exit(1)
		}
		defer dashboard.Close()

		// Override callbacks to feed dashboard
		origOnGen := evolver.OnGeneration
		evolver.OnGeneration = func(gen int, stats evolution.EvolverStats) {
			// Record history
			snapshot := evolution.SnapshotFromStats(stats, len(evolver.GetPopulation()))
			history = append(history, snapshot)

			// Update dashboard
			dashboard.OnGeneration(gen, stats, evolver.GetPopulation())
			dashboard.OnAntiHackUpdate(evolver.AntiHack.Summary())

			// Call original if needed
			if origOnGen != nil && !*visualize {
				origOnGen(gen, stats)
			}
		}

		evolver.OnNewBest = func(variant *evolution.AgentVariant) {
			dashboard.OnNewBest(variant)
		}

		// Start dashboard in background
		go func() {
			if err := dashboard.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "dashboard error: %v\n", err)
			}
			// Dashboard closed, stop evolution
			evolver.Stop()
			cancel()
		}()

		// Use dashboard context
		ctx = dashboard.Context()
	} else {
		go func() {
			<-sigCh
			fmt.Println("\nReceived interrupt, stopping evolution...")
			evolver.Stop()
			cancel()
		}()

		// Print header (only in non-visualize mode)
		fmt.Println()
		fmt.Println("╔═══════════════════════════════════════════════════════════╗")
		fmt.Println("║     SHRUBUNDER VARIATION MACHINE - Evolution Runner       ║")
		fmt.Println("╠═══════════════════════════════════════════════════════════╣")
		fmt.Printf("║  Specs: %-50d ║\n", len(specs))
		fmt.Printf("║  Population: %-46d ║\n", *popSize)
		fmt.Printf("║  Generations: %-45d ║\n", *generations)
		fmt.Printf("║  Mutation rate: %-43.2f ║\n", *mutationRate)
		fmt.Printf("║  Crossover rate: %-42.2f ║\n", *crossoverRate)
		fmt.Printf("║  Parallel evals: %-42d ║\n", *parallel)
		fmt.Println("╚═══════════════════════════════════════════════════════════╝")
		fmt.Println()
	}

	// Run evolution
	startTime := time.Now()
	err = evolver.Run(ctx)
	totalTime := time.Since(startTime)

	if err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "\nerror: evolution failed: %v\n", err)
		os.Exit(1)
	}

	// Signal dashboard that evolution is complete
	if dashboard != nil {
		dashboard.Stop()
	}

	// Print final results
	stats := evolver.GetStats()
	best := evolver.GetBest()

	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║                    EVOLUTION COMPLETE                     ║")
	fmt.Println("╠═══════════════════════════════════════════════════════════╣")
	fmt.Printf("║  Total generations: %-39d ║\n", stats.Generation+1)
	fmt.Printf("║  Total variants:    %-39d ║\n", stats.TotalVariants)
	fmt.Printf("║  Total evaluations: %-39d ║\n", stats.TotalEvaluations)
	fmt.Printf("║  Blocked variants:  %-39d ║\n", stats.BlockedVariants)
	fmt.Printf("║  Successful proofs: %-39d ║\n", stats.SuccessfulProofs)
	fmt.Printf("║  Novel capabilities: %-38d ║\n", stats.NovelCapabilities)
	fmt.Printf("║  Unique niches:     %-39d ║\n", stats.UniqueNiches)
	fmt.Printf("║  Best fitness:      %-39.4f ║\n", stats.BestFitness)
	fmt.Printf("║  Total time:        %-39v ║\n", totalTime.Truncate(time.Second))
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")

	// Print anti-hack summary
	hackSummary := evolver.AntiHack.Summary()
	fmt.Println()
	fmt.Println("Anti-Hack Summary:")
	fmt.Printf("  Total violations: %d\n", hackSummary.TotalViolations)
	fmt.Printf("  Blocked count:    %d\n", hackSummary.BlockedCount)
	for vtype, count := range hackSummary.ViolationsByType {
		fmt.Printf("  - %s: %d\n", vtype, count)
	}

	// Print best variant details
	if best != nil {
		fmt.Println()
		fmt.Println("Best Variant:")
		fmt.Printf("  ID:          %s\n", best.ID)
		fmt.Printf("  Generation:  %d\n", best.Generation)
		if best.Fitness != nil {
			fmt.Printf("  Utility:     %.4f\n", best.Fitness.VerifiedUtility)
			fmt.Printf("  Proof rate:  %.2f%%\n", best.Fitness.ProofSuccessRate*100)
			fmt.Printf("  Novelty:     %.4f\n", best.Fitness.NoveltyScore)
			fmt.Printf("  Complexity:  %.2f\n", best.Fitness.AvgProofComplexity)
		}
		fmt.Println()
		fmt.Println("  Genome:")
		fmt.Printf("    Loop: iterations=%d, candidates=%d, threshold=%.3f\n",
			best.LoopConfig.MaxIterations,
			best.LoopConfig.MaxCandidatesPerIter,
			best.LoopConfig.ImprovementThreshold)
		fmt.Printf("    Strategy: type=%s, explore=%.2f, novelty=%.2f\n",
			best.Strategy.Type,
			best.Strategy.ExplorationRate,
			best.Strategy.NoveltyWeight)
	}

	// Write output file if specified
	if *outputFile != "" {
		result := struct {
			Stats       evolution.EvolverStats          `json:"stats"`
			History     []evolution.GenerationSnapshot  `json:"history"`
			BestVariant *evolution.AgentVariant         `json:"best_variant"`
			Population  []*evolution.AgentVariant       `json:"population"`
			AntiHack    *verify.AntiHackSummary         `json:"anti_hack"`
		}{
			Stats:       stats,
			History:     history,
			BestVariant: best,
			Population:  evolver.GetPopulation(),
			AntiHack:    hackSummary,
		}

		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to marshal results: %v\n", err)
		} else {
			if err := os.WriteFile(*outputFile, data, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to write output file: %v\n", err)
			} else {
				fmt.Printf("\nResults written to: %s\n", *outputFile)
			}
		}
	}

	fmt.Println()
}

// loadSpecs loads all spec JSON files from a directory.
func loadSpecs(dir string) ([]*ir.Spec, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	specs := make([]*ir.Spec, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to read %s: %v\n", path, err)
			continue
		}

		// Try to parse as a full IR document first
		var doc ir.Document
		if err := json.Unmarshal(data, &doc); err == nil && doc.Spec.Name != "" {
			specs = append(specs, &doc.Spec)
			continue
		}

		// Try to parse as a standalone spec
		var spec ir.Spec
		if err := json.Unmarshal(data, &spec); err == nil && spec.Name != "" {
			specs = append(specs, &spec)
			continue
		}

		fmt.Fprintf(os.Stderr, "warning: failed to parse %s as spec\n", path)
	}

	return specs, nil
}

// PipelineValidator wraps the pipeline orchestrator as a Validator.
type PipelineValidator struct {
	Orchestrator *pipeline.Orchestrator
}

// Validate runs the pipeline for a spec.
func (v *PipelineValidator) Validate(ctx context.Context, spec *ir.Spec, config *evolution.VariantConfig) (*evolution.ValidationResult, error) {
	// Build an IR document from the spec with a default candidate
	doc := &ir.Document{
		Spec: *spec,
		Candidate: ir.Candidate{
			Name:      spec.Name + "Candidate",
			Transform: spec.Step, // Use step transform as default candidate
		},
		Proof: ir.Proof{
			Name: spec.Name + "Proof",
			Auto: true,
		},
	}

	result, err := v.Orchestrator.Validate(ctx, doc)
	if err != nil {
		return nil, err
	}

	return &evolution.ValidationResult{
		Success:       result.Success,
		ProofArtifact: nil,
		ProofSteps:    result.Metrics.ProofSteps,
		Complexity:    result.Metrics.Complexity,
		Duration:      result.Duration,
		LeanVersion:   "lean4",
		LeanOutput:    "",
	}, nil
}

// SimulationValidator provides a fake validator for testing.
type SimulationValidator struct {
	seed int64
	rng  *xorshift
}

// xorshift is a simple PRNG for simulation.
type xorshift struct {
	state uint64
}

func newXorshift(seed int64) *xorshift {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &xorshift{state: uint64(seed)}
}

func (x *xorshift) next() uint64 {
	x.state ^= x.state << 13
	x.state ^= x.state >> 7
	x.state ^= x.state << 17
	return x.state
}

func (x *xorshift) float64() float64 {
	return float64(x.next()%1000000) / 1000000.0
}

func (x *xorshift) intn(n int) int {
	return int(x.next() % uint64(n))
}

// NewSimulationValidator creates a simulation validator.
func NewSimulationValidator(seed int64) *SimulationValidator {
	return &SimulationValidator{
		seed: seed,
		rng:  newXorshift(seed),
	}
}

// Validate simulates validation with probabilistic success.
func (v *SimulationValidator) Validate(ctx context.Context, spec *ir.Spec, config *evolution.VariantConfig) (*evolution.ValidationResult, error) {
	// Simulate some work
	time.Sleep(time.Duration(10+v.rng.intn(50)) * time.Millisecond)

	// Probability of success based on config quality
	baseProb := 0.3
	if config.EnableCEGIS {
		baseProb += 0.2
	}
	if config.EnableKnowledgeReuse {
		baseProb += 0.1
	}
	if config.MaxIterations > 50 {
		baseProb += 0.1
	}
	if config.MaxCandidatesPerIter > 5 {
		baseProb += 0.1
	}

	success := v.rng.float64() < baseProb

	complexity := 5 + v.rng.intn(50)
	if !success {
		complexity = v.rng.intn(10) // Failed proofs have low complexity
	}

	return &evolution.ValidationResult{
		Success:       success,
		ProofArtifact: nil,
		ProofSteps:    10 + v.rng.intn(100),
		Complexity:    complexity,
		Duration:      time.Duration(100+v.rng.intn(500)) * time.Millisecond,
		LeanVersion:   "simulation",
		LeanOutput:    "",
	}, nil
}