// Package pipeline provides the proof validation orchestration.
package pipeline

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/lean"
	"github.com/neurosymbolic/validator/internal/store"
)

// Orchestrator coordinates the proof validation pipeline.
type Orchestrator struct {
	LeanRunner *lean.Runner
	Store      *store.Store
	GenDir     string // Relative path for generated files
}

// Config holds configuration for the orchestrator.
type Config struct {
	LeanProjectDir string
	StoreDir       string
	Timeout        time.Duration
}

// NewOrchestrator creates a new orchestrator.
func NewOrchestrator(cfg Config) (*Orchestrator, error) {
	runner := lean.NewRunner(cfg.LeanProjectDir)
	if cfg.Timeout > 0 {
		runner.Timeout = cfg.Timeout
	}

	st, err := store.New(cfg.StoreDir)
	if err != nil {
		return nil, fmt.Errorf("creating store: %w", err)
	}

	return &Orchestrator{
		LeanRunner: runner,
		Store:      st,
		GenDir:     "Validation/Generated",
	}, nil
}

// ValidationResult represents the outcome of validating an IR document.
type ValidationResult struct {
	Success      bool
	ProofChecked bool
	BuildResult  *lean.Result
	Error        error
	ArtifactID   string
	Duration     time.Duration
}

// Validate runs the full validation pipeline for an IR document.
func (o *Orchestrator) Validate(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
	start := time.Now()

	result := &ValidationResult{}

	// Step 1: Validate IR document
	if err := doc.Validate(); err != nil {
		result.Error = fmt.Errorf("IR validation failed: %w", err)
		result.Duration = time.Since(start)
		return result, nil
	}

	// Step 2: Generate Lean code
	gen := ir.NewLeanGenerator(doc)

	specCode, err := gen.GenerateSpec()
	if err != nil {
		result.Error = fmt.Errorf("generating spec: %w", err)
		result.Duration = time.Since(start)
		return result, nil
	}

	candidateCode, err := gen.GenerateCandidate()
	if err != nil {
		result.Error = fmt.Errorf("generating candidate: %w", err)
		result.Duration = time.Since(start)
		return result, nil
	}

	proofCode, err := gen.GenerateProof()
	if err != nil {
		result.Error = fmt.Errorf("generating proof: %w", err)
		result.Duration = time.Since(start)
		return result, nil
	}

	runCode := gen.GenerateRun()

	// Step 3: Write generated files
	files := map[string]string{
		filepath.Join(o.GenDir, doc.Spec.Name+".lean"):           specCode,
		filepath.Join(o.GenDir, doc.Candidate.Name+".lean"):      candidateCode,
		filepath.Join(o.GenDir, doc.Proof.Name+"Proof.lean"):     proofCode,
		filepath.Join(o.GenDir, "Run.lean"):                      runCode,
	}

	for path, content := range files {
		if err := o.LeanRunner.WriteFile(path, content); err != nil {
			result.Error = fmt.Errorf("writing %s: %w", path, err)
			result.Duration = time.Since(start)
			return result, nil
		}
	}

	// Step 4: Run Lean build
	buildResult, err := o.LeanRunner.Build(ctx)
	if err != nil {
		result.Error = fmt.Errorf("lean build failed: %w", err)
		result.Duration = time.Since(start)
		return result, nil
	}

	result.BuildResult = buildResult
	result.ProofChecked = true

	if buildResult.TimedOut {
		result.Error = fmt.Errorf("proof checking timed out after %v", o.LeanRunner.Timeout)
		result.Duration = time.Since(start)
		return result, nil
	}

	if !buildResult.Success {
		result.Error = fmt.Errorf("proof checking failed")
		result.Duration = time.Since(start)
		return result, nil
	}

	result.Success = true

	// Step 5: Store artifact
	artifact := store.Artifact{
		SpecName:      doc.Spec.Name,
		CandidateName: doc.Candidate.Name,
		ProofName:     doc.Proof.Name,
		Success:       true,
		Timestamp:     time.Now(),
		Duration:      time.Since(start),
	}

	artifactID, err := o.Store.Save(artifact)
	if err != nil {
		// Non-fatal: log but continue
		fmt.Printf("warning: failed to store artifact: %v\n", err)
	} else {
		result.ArtifactID = artifactID
	}

	result.Duration = time.Since(start)
	return result, nil
}
