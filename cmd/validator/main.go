// Package main provides the CLI entry point for the validator.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/pipeline"
)

func main() {
	// Parse command-line flags
	var (
		irFile     = flag.String("ir", "", "Path to IR JSON file (required)")
		leanDir    = flag.String("lean-dir", "", "Path to Lean project directory (default: ./validation)")
		storeDir   = flag.String("store-dir", "", "Path to artifact store directory (default: ./artifacts)")
		timeout    = flag.Duration("timeout", 60*time.Second, "Timeout for proof checking")
		verbose    = flag.Bool("v", false, "Verbose output")
	)
	flag.Parse()

	if *irFile == "" {
		fmt.Fprintln(os.Stderr, "error: -ir flag is required")
		flag.Usage()
		os.Exit(1)
	}

	// Determine working directory
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: getting working directory: %v\n", err)
		os.Exit(1)
	}

	// Set defaults
	if *leanDir == "" {
		*leanDir = filepath.Join(workDir, "validation")
	}
	if *storeDir == "" {
		*storeDir = filepath.Join(workDir, "artifacts")
	}

	// Load IR document
	if *verbose {
		fmt.Printf("Loading IR from %s\n", *irFile)
	}

	doc, err := ir.LoadFromFile(*irFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: loading IR: %v\n", err)
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("Spec: %s, Candidate: %s, Proof: %s\n",
			doc.Spec.Name, doc.Candidate.Name, doc.Proof.Name)
	}

	// Create orchestrator
	cfg := pipeline.Config{
		LeanProjectDir: *leanDir,
		StoreDir:       *storeDir,
		Timeout:        *timeout,
	}

	orch, err := pipeline.NewOrchestrator(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: creating orchestrator: %v\n", err)
		os.Exit(1)
	}

	// Run validation
	if *verbose {
		fmt.Println("Running validation...")
	}

	ctx := context.Background()
	result, err := orch.Validate(ctx, doc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: validation failed: %v\n", err)
		os.Exit(1)
	}

	// Print result
	if result.Success {
		fmt.Printf("✓ Proof validated successfully\n")
		fmt.Printf("  Duration: %v\n", result.Duration)
		if result.ArtifactID != "" {
			fmt.Printf("  Artifact: %s\n", result.ArtifactID)
		}
		os.Exit(0)
	}

	fmt.Printf("✗ Validation failed\n")
	if result.Error != nil {
		fmt.Printf("  Error: %v\n", result.Error)
	}

	if result.BuildResult != nil && *verbose {
		if result.BuildResult.Stderr != "" {
			fmt.Printf("\nBuild output:\n%s\n", result.BuildResult.Stderr)
		}
		for _, d := range result.BuildResult.Diagnostics {
			fmt.Printf("  %s:%d: %s: %s\n", d.File, d.Line, d.Severity, d.Message)
		}
	}

	os.Exit(1)
}
