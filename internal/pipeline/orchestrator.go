// Package pipeline provides the proof validation orchestration.
package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/neurosymbolic/validator/internal/cache"
	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/knowledge"
	"github.com/neurosymbolic/validator/internal/lean"
	"github.com/neurosymbolic/validator/internal/metrics"
	"github.com/neurosymbolic/validator/internal/store"
)

// Orchestrator coordinates the proof validation pipeline.
type Orchestrator struct {
	LeanRunner      *lean.Runner
	Store           *store.Store
	Cache           *cache.PersistentCache
	SimilarityCache *cache.SimilarityCache
	Evaluator       *metrics.Evaluator
	GenDir          string // Relative path for generated files
	DiagParser      *lean.DiagnosticsParser
	Complexity      *metrics.ComplexityCalculator
}

// Config holds configuration for the orchestrator.
type Config struct {
	LeanProjectDir      string
	StoreDir            string
	CacheDir            string
	CacheCapacity       int
	Timeout             time.Duration
	KnowledgeGraph      *knowledge.GraphStore
	SimilarityThreshold float64 // Default: 0.85
	EnableSimilarity    bool    // Enable similarity cache lookup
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

	// Initialize cache
	cacheDir := cfg.CacheDir
	if cacheDir == "" {
		cacheDir = filepath.Join(cfg.StoreDir, "cache")
	}
	cacheCapacity := cfg.CacheCapacity
	if cacheCapacity <= 0 {
		cacheCapacity = 100
	}
	proofCache, err := cache.NewPersistent(cacheCapacity, filepath.Join(cacheDir, "proofs.json"))
	if err != nil {
		// Non-fatal: continue without persistent cache
		proofCache = &cache.PersistentCache{Cache: cache.New(cacheCapacity)}
	}

	// Initialize similarity cache if enabled
	var simCache *cache.SimilarityCache
	if cfg.EnableSimilarity {
		threshold := cfg.SimilarityThreshold
		if threshold <= 0 {
			threshold = 0.85
		}
		simCache, err = cache.NewSimilarityCache(cache.SimilarityCacheConfig{
			Capacity:  cacheCapacity,
			CachePath: filepath.Join(cacheDir, "proofs.json"),
			Graph:     cfg.KnowledgeGraph,
			Threshold: threshold,
		})
		if err != nil {
			// Non-fatal: continue without similarity cache
			simCache = nil
		}
	}
	if simCache != nil {
		// Use a single persistent cache instance for both paths.
		proofCache = simCache.PersistentCache
	}

	return &Orchestrator{
		LeanRunner:      runner,
		Store:           st,
		Cache:           proofCache,
		SimilarityCache: simCache,
		Evaluator:       metrics.NewEvaluator(),
		GenDir:          "Validation/Generated",
		DiagParser:      lean.NewDiagnosticsParser(),
		Complexity:      metrics.NewComplexityCalculator(),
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

	// Metrics contains quantitative measurements.
	Metrics *metrics.MetricReport

	// Diagnostics contains enhanced error information.
	Diagnostics []lean.EnhancedDiagnostic

	// CacheHit indicates if the result was retrieved from cache.
	CacheHit bool

	// SimilarityHint contains information about similar cached proofs.
	SimilarityHint *cache.SimilarityHint

	// Decision contains the accept/reject decision when comparing to baseline.
	Decision *metrics.AcceptDecision
}

// Validate runs the full validation pipeline for an IR document.
func (o *Orchestrator) Validate(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
	start := time.Now()

	result := &ValidationResult{
		Metrics: metrics.NewMetricReport(),
	}

	// Compute IR hash for caching
	irJSON, _ := json.Marshal(doc)
	irHash := cache.ComputeKey(irJSON)
	result.Metrics.IRHash = irHash

	// Calculate complexity
	result.Metrics.Complexity = o.Complexity.CalculateIRComplexity(irJSON)

	// Step 1: Check cache (with similarity if enabled)
	if o.SimilarityCache != nil {
		cached, hint := o.SimilarityCache.GetWithSimilarity(irJSON)
		if cached != nil {
			result.CacheHit = true
			result.Success = cached.Success
			result.ProofChecked = true
			result.Duration = time.Since(start)
			result.Metrics.SetDuration(time.Duration(cached.Duration) * time.Millisecond)
			result.Metrics.ReuseRatio = 1.0
			result.Metrics.ProofSuccess = cached.Success
			if !cached.Success {
				result.Error = fmt.Errorf("cached: proof failed")
			}
			return result, nil
		}
		// Store similarity hint for potential use during proof generation
		if hint != nil {
			result.SimilarityHint = hint
			result.Metrics.ReuseRatio = hint.Similarity
		}
	} else if cached := o.Cache.Get(irHash); cached != nil {
		result.CacheHit = true
		result.Success = cached.Success
		result.ProofChecked = true
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(time.Duration(cached.Duration) * time.Millisecond)
		result.Metrics.ReuseRatio = 1.0
		result.Metrics.ProofSuccess = cached.Success
		if !cached.Success {
			result.Error = fmt.Errorf("cached: proof failed")
		}
		return result, nil
	}

	// Step 2: Validate IR document
	if err := doc.Validate(); err != nil {
		result.Error = fmt.Errorf("IR validation failed: %w", err)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		return result, nil
	}

	// Step 3: Generate Lean code
	gen := ir.NewLeanGenerator(doc)

	specCode, err := gen.GenerateSpec()
	if err != nil {
		result.Error = fmt.Errorf("generating spec: %w", err)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		return result, nil
	}

	candidateCode, err := gen.GenerateCandidate()
	if err != nil {
		result.Error = fmt.Errorf("generating candidate: %w", err)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		return result, nil
	}

	proofCode, err := gen.GenerateProof()
	if err != nil {
		result.Error = fmt.Errorf("generating proof: %w", err)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		return result, nil
	}

	runCode := gen.GenerateRun()

	// Step 4: Write generated files
	files := map[string]string{
		filepath.Join(o.GenDir, doc.Spec.Name+".lean"):       specCode,
		filepath.Join(o.GenDir, doc.Candidate.Name+".lean"):  candidateCode,
		filepath.Join(o.GenDir, doc.Proof.Name+"Proof.lean"): proofCode,
		filepath.Join(o.GenDir, "Run.lean"):                  runCode,
	}

	for path, content := range files {
		if err := o.LeanRunner.WriteFile(path, content); err != nil {
			result.Error = fmt.Errorf("writing %s: %w", path, err)
			result.Duration = time.Since(start)
			result.Metrics.SetDuration(result.Duration)
			return result, nil
		}
	}

	// Step 5: Run Lean build
	buildResult, err := o.LeanRunner.Build(ctx)
	if err != nil {
		result.Error = fmt.Errorf("lean build failed: %w", err)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		return result, nil
	}

	result.BuildResult = buildResult
	result.ProofChecked = true

	// Parse enhanced diagnostics
	result.Diagnostics = o.DiagParser.ParseOutput(buildResult.Stderr)

	// Count errors and warnings
	for _, d := range result.Diagnostics {
		switch d.Severity {
		case "error":
			result.Metrics.ErrorCount++
		case "warning":
			result.Metrics.WarningCount++
		}
	}

	if buildResult.TimedOut {
		result.Error = fmt.Errorf("proof checking timed out after %v", o.LeanRunner.Timeout)
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		o.cacheResult(irHash, false, result.Duration)
		return result, nil
	}

	if !buildResult.Success {
		result.Error = fmt.Errorf("proof checking failed")
		result.Duration = time.Since(start)
		result.Metrics.SetDuration(result.Duration)
		o.cacheResult(irHash, false, result.Duration)
		return result, nil
	}

	result.Success = true
	result.Metrics.ProofSuccess = true

	// Step 6: Store artifact with metrics
	artifact := store.Artifact{
		SpecName:      doc.Spec.Name,
		CandidateName: doc.Candidate.Name,
		ProofName:     doc.Proof.Name,
		Success:       true,
		Timestamp:     time.Now(),
		Duration:      time.Since(start),
		IRHash:        irHash,
		Metrics: &store.MetricData{
			DurationMs:   result.Metrics.DurationMs,
			ProofSteps:   result.Metrics.ProofSteps,
			Complexity:   result.Metrics.Complexity,
			ReuseRatio:   result.Metrics.ReuseRatio,
			ErrorCount:   result.Metrics.ErrorCount,
			WarningCount: result.Metrics.WarningCount,
		},
	}

	artifactID, err := o.Store.Save(artifact)
	if err != nil {
		// Non-fatal: log but continue
		fmt.Printf("warning: failed to store artifact: %v\n", err)
	} else {
		result.ArtifactID = artifactID
	}

	result.Duration = time.Since(start)
	result.Metrics.SetDuration(result.Duration)

	// Cache the result
	o.cacheResult(irHash, true, result.Duration)

	// Populate knowledge graph with successful proof
	o.populateKnowledgeGraph(ctx, doc, result)

	return result, nil
}

// cacheResult stores a proof result in the cache.
func (o *Orchestrator) cacheResult(irHash string, success bool, duration time.Duration) {
	entry := &cache.Entry{
		Key:       irHash,
		Success:   success,
		Timestamp: time.Now(),
		Duration:  duration.Milliseconds(),
	}
	o.Cache.Put(entry)

	// Persist cache (non-fatal if fails)
	_ = o.Cache.Save()
}

// ValidateWithBaseline validates and compares against a baseline.
func (o *Orchestrator) ValidateWithBaseline(ctx context.Context, doc *ir.Document, baselineID string) (*ValidationResult, error) {
	result, err := o.Validate(ctx, doc)
	if err != nil {
		return result, err
	}

	// Load baseline for comparison
	var baselineMetrics *metrics.MetricReport
	if baselineID != "" {
		baseline, err := o.Store.Load(baselineID)
		if err == nil && baseline.Metrics != nil {
			baselineMetrics = &metrics.MetricReport{
				ProofSuccess: baseline.Success,
				DurationMs:   baseline.Metrics.DurationMs,
				ProofSteps:   baseline.Metrics.ProofSteps,
				Complexity:   baseline.Metrics.Complexity,
				ReuseRatio:   baseline.Metrics.ReuseRatio,
				ErrorCount:   baseline.Metrics.ErrorCount,
			}
		}
	}

	// Make accept/reject decision
	decision := o.Evaluator.ShouldAccept(result.Metrics, baselineMetrics)
	result.Decision = &decision

	return result, nil
}

// GetCacheStats returns cache performance statistics.
func (o *Orchestrator) GetCacheStats() cache.Stats {
	return o.Cache.Stats()
}

// populateKnowledgeGraph adds successful proofs to the knowledge graph.
// This method is called after validation succeeds to enable proof reuse.
// Errors are handled gracefully and do not affect the validation result.
func (o *Orchestrator) populateKnowledgeGraph(ctx context.Context, doc *ir.Document, result *ValidationResult) {
	// Only populate on successful validation
	if !result.Success {
		return
	}

	// Check if we have access to the knowledge graph
	if o.SimilarityCache == nil || !o.SimilarityCache.HasGraph() {
		return
	}

	graph := o.SimilarityCache.Graph()
	if graph == nil {
		return
	}

	// Use IRHash as unique identifier prefix to avoid duplicates
	irHash := result.Metrics.IRHash

	// Check for existing spec node with this IRHash
	specNodeID := "spec-" + irHash
	if existing := graph.GetNode(specNodeID); existing != nil {
		// Already populated, skip
		return
	}

	// Create spec node
	specNode := knowledge.NewNode(knowledge.NodeSpec, doc.Spec.Name)
	specNode.ID = specNodeID
	specNode.Description = fmt.Sprintf("Specification for %s with state type %s", doc.Spec.Name, doc.Spec.State)

	specContent := &knowledge.SpecContent{
		State:  doc.Spec.State,
		Inv:    doc.Spec.Inv.Raw(),
		Goal:   doc.Spec.Goal.Raw(),
		Step:   doc.Spec.Step.Raw(),
		Metric: doc.Spec.Metric.Raw(),
	}
	if err := specNode.SetContent(specContent); err != nil {
		// Non-fatal: log and continue
		fmt.Printf("warning: failed to set spec content for knowledge graph: %v\n", err)
		return
	}

	if err := graph.AddNode(specNode); err != nil {
		fmt.Printf("warning: failed to add spec node to knowledge graph: %v\n", err)
		return
	}

	// Create candidate node
	candidateNodeID := "candidate-" + irHash
	candidateNode := knowledge.NewNode(knowledge.NodeCandidate, doc.Candidate.Name)
	candidateNode.ID = candidateNodeID
	candidateNode.Description = fmt.Sprintf("Candidate transformation %s", doc.Candidate.Name)

	candidateContent := &knowledge.CandidateContent{
		Transform: doc.Candidate.Transform.Raw(),
	}
	if err := candidateNode.SetContent(candidateContent); err != nil {
		fmt.Printf("warning: failed to set candidate content for knowledge graph: %v\n", err)
		return
	}

	if err := graph.AddNode(candidateNode); err != nil {
		fmt.Printf("warning: failed to add candidate node to knowledge graph: %v\n", err)
		return
	}

	// Create proof node
	proofNodeID := "proof-" + irHash
	proofNode := knowledge.NewNode(knowledge.NodeProof, doc.Proof.Name)
	proofNode.ID = proofNodeID
	proofNode.Description = fmt.Sprintf("Proof %s (auto=%t)", doc.Proof.Name, doc.Proof.Auto)

	// Extract tactics from proof configuration
	var tactics []string
	if doc.Proof.Auto {
		tactics = []string{"decide", "native_decide", "omega", "simp", "rfl"}
	} else {
		tactics = []string{"custom"}
	}

	proofContent := &knowledge.ProofContent{
		Tactics:    tactics,
		Success:    result.Success,
		DurationMs: result.Duration.Milliseconds(),
		Metrics: map[string]interface{}{
			"proof_steps":   result.Metrics.ProofSteps,
			"complexity":    result.Metrics.Complexity,
			"reuse_ratio":   result.Metrics.ReuseRatio,
			"error_count":   result.Metrics.ErrorCount,
			"warning_count": result.Metrics.WarningCount,
		},
	}
	if err := proofNode.SetContent(proofContent); err != nil {
		fmt.Printf("warning: failed to set proof content for knowledge graph: %v\n", err)
		return
	}

	if err := graph.AddNode(proofNode); err != nil {
		fmt.Printf("warning: failed to add proof node to knowledge graph: %v\n", err)
		return
	}

	// Create edge: proof proves spec
	provesEdge := knowledge.NewEdge(knowledge.EdgeProves, proofNodeID, specNodeID)
	provesEdge.Weight = 1.0
	provesEdge.Metadata["candidate_id"] = candidateNodeID
	provesEdge.Metadata["duration_ms"] = result.Duration.Milliseconds()
	provesEdge.Metadata["success"] = result.Success

	if err := graph.AddEdge(provesEdge); err != nil {
		fmt.Printf("warning: failed to add proves edge to knowledge graph: %v\n", err)
		// Don't return - edge creation failure is acceptable
	}

	// Create edge: proof depends on candidate
	dependsEdge := knowledge.NewEdge(knowledge.EdgeDependsOn, proofNodeID, candidateNodeID)
	dependsEdge.Weight = 1.0
	if err := graph.AddEdge(dependsEdge); err != nil {
		fmt.Printf("warning: failed to add depends-on edge to knowledge graph: %v\n", err)
	}

	// Save the graph (non-fatal if fails)
	if err := graph.Save(); err != nil {
		fmt.Printf("warning: failed to save knowledge graph: %v\n", err)
	}
}
