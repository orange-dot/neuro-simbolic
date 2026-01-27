// Command benchmark runs the benchmark suite.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/neurosymbolic/validator/benchmarks"
	"github.com/neurosymbolic/validator/internal/pipeline"
)

func main() {
	// Flags
	specsDir := flag.String("specs", "./benchmarks/specs", "Directory containing benchmark specs")
	leanDir := flag.String("lean-dir", "./validation", "Lean project directory")
	storeDir := flag.String("store-dir", "./artifacts", "Artifact store directory")
	timeout := flag.Duration("timeout", 2*time.Minute, "Timeout per benchmark")
	difficulty := flag.String("difficulty", "", "Filter by difficulty (easy/medium/hard)")
	baseline := flag.String("baseline", "", "Path to baseline result for comparison")
	output := flag.String("output", "", "Path to save results")
	verbose := flag.Bool("v", false, "Verbose output")

	flag.Parse()

	// Create orchestrator
	cfg := pipeline.Config{
		LeanProjectDir: *leanDir,
		StoreDir:       *storeDir,
		Timeout:        *timeout,
	}

	orchestrator, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating orchestrator: %v\n", err)
		os.Exit(1)
	}

	// Create and load suite
	suite := benchmarks.NewSuite("neuro-symbolic-benchmarks", orchestrator)
	suite.Timeout = *timeout
	suite.Verbose = *verbose

	if err := suite.LoadFromDir(*specsDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading benchmarks: %v\n", err)
		os.Exit(1)
	}

	if len(suite.Benchmarks) == 0 {
		fmt.Fprintf(os.Stderr, "No benchmarks found in %s\n", *specsDir)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d benchmarks\n", len(suite.Benchmarks))

	// Run benchmarks
	ctx := context.Background()
	var result *benchmarks.SuiteResult

	if *difficulty != "" {
		diff := benchmarks.Difficulty(*difficulty)
		result, err = suite.RunByDifficulty(ctx, diff)
	} else {
		result, err = suite.Run(ctx)
	}

	if err != nil && err != context.DeadlineExceeded && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Error running benchmarks: %v\n", err)
		os.Exit(1)
	}

	// Print summary
	fmt.Printf("\n=== Benchmark Results ===\n")
	fmt.Printf("Total: %d | Passed: %d | Failed: %d | Unexpected: %d\n",
		result.Summary.Total, result.Summary.Passed,
		result.Summary.Failed, result.Summary.Unexpected)
	fmt.Printf("Duration: %v (avg: %v, median: %v)\n",
		result.Duration, result.Summary.AverageDuration, result.Summary.MedianDuration)

	fmt.Printf("\nBy Difficulty:\n")
	for diff, stats := range result.Summary.ByDifficulty {
		fmt.Printf("  %s: %d/%d passed (avg: %v)\n",
			diff, stats.Passed, stats.Total, stats.Average)
	}

	// Compare with baseline if provided
	if *baseline != "" {
		baselineResult, err := benchmarks.LoadResult(*baseline)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not load baseline: %v\n", err)
		} else {
			comparison := benchmarks.Compare(baselineResult, result)
			fmt.Printf("\n=== Comparison with Baseline ===\n")
			fmt.Printf("Status: %s\n", comparison.OverallStatus)

			if len(comparison.Changes) > 0 {
				fmt.Printf("\nChanges:\n")
				for _, change := range comparison.Changes {
					fmt.Printf("  %s: %s (%v -> %v)\n",
						change.Name, change.Type,
						change.BaselineDuration, change.CurrentDuration)
				}
			}
		}
	}

	// Save results if requested
	if *output != "" {
		if err := benchmarks.SaveResult(result, *output); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not save results: %v\n", err)
		} else {
			fmt.Printf("\nResults saved to %s\n", *output)
		}
	}

	// Exit with error if any unexpected results
	if result.Summary.Unexpected > 0 {
		os.Exit(1)
	}
}
