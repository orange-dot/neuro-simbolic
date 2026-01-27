// Package improvement provides the self-improvement loop with safety guarantees.
package improvement

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/neurosymbolic/validator/internal/audit"
	"github.com/neurosymbolic/validator/internal/cache"
	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/knowledge"
	"github.com/neurosymbolic/validator/internal/lean"
	"github.com/neurosymbolic/validator/internal/llm"
	"github.com/neurosymbolic/validator/internal/metrics"
	"github.com/neurosymbolic/validator/internal/rewrite"
	"github.com/neurosymbolic/validator/internal/synthesis"
)

// Loop orchestrates the proof-driven self-improvement process.
type Loop struct {
	mu sync.RWMutex

	// Config holds loop configuration.
	Config LoopConfig

	// Verifier validates candidates against specifications.
	Verifier synthesis.Verifier

	// RewriteEngine generates candidate transformations.
	RewriteEngine *rewrite.Engine

	// LLMGenerator generates candidates using an LLM (optional).
	LLMGenerator *llm.Generator

	// RepairEngine repairs failed candidates.
	RepairEngine *synthesis.RepairEngine

	// SafetyChecker enforces safety invariants.
	SafetyChecker *SafetyChecker

	// UtilityFunction evaluates candidate quality.
	UtilityFunction *UtilityFunction

	// Evaluator compares metric reports.
	Evaluator *metrics.Evaluator

	// KnowledgeGraph stores proof artifacts and relationships.
	KnowledgeGraph *knowledge.GraphStore

	// SimilarityCache for finding similar proofs with hints.
	SimilarityCache *cache.SimilarityCache

	// AuditTrail records all decisions.
	AuditTrail *audit.Trail

	// ConvergenceDetector tracks loop convergence.
	ConvergenceDetector *ConvergenceDetector

	// ProgressReporter emits progress events during the loop.
	ProgressReporter *ProgressReporter

	// State holds current loop state.
	State *LoopState

	// Stats tracks loop statistics.
	Stats LoopStats
}

// LoopConfig configures the improvement loop.
type LoopConfig struct {
	// MaxIterations limits total improvement iterations.
	MaxIterations int

	// MaxCandidatesPerIteration limits candidates explored per iteration.
	MaxCandidatesPerIteration int

	// ImprovementThreshold is the minimum improvement to accept a candidate.
	ImprovementThreshold float64

	// Timeout for the entire loop.
	Timeout time.Duration

	// IterationTimeout for each iteration.
	IterationTimeout time.Duration

	// EnableCEGIS enables CEGIS repair for failed candidates.
	EnableCEGIS bool

	// EnableKnowledgeReuse enables searching for similar proofs.
	EnableKnowledgeReuse bool

	// EnableLLM enables LLM-based candidate generation.
	EnableLLM bool

	// LLMPriority determines when to use LLM vs rewrite engine.
	// "llm_first" = try LLM first, fallback to rewrite
	// "rewrite_first" = try rewrite first, use LLM for exploration
	// "combined" = use both and merge results
	LLMPriority string

	// StopOnFirstImprovement stops after finding any improvement.
	StopOnFirstImprovement bool

	// EnableConvergenceDetection enables intelligent convergence detection.
	EnableConvergenceDetection bool

	// ConvergenceConfig configures convergence detection behavior.
	ConvergenceConfig ConvergenceConfig

	// Verbose enables detailed logging.
	Verbose bool
}

// DefaultLoopConfig returns default configuration.
func DefaultLoopConfig() LoopConfig {
	return LoopConfig{
		MaxIterations:              100,
		MaxCandidatesPerIteration:  20,
		ImprovementThreshold:       0.01,
		Timeout:                    30 * time.Minute,
		IterationTimeout:           5 * time.Minute,
		EnableCEGIS:                true,
		EnableKnowledgeReuse:       true,
		EnableLLM:                  false, // Off by default, requires API key
		LLMPriority:                "combined",
		StopOnFirstImprovement:     false,
		EnableConvergenceDetection: true,
		ConvergenceConfig:          DefaultConvergenceConfig(),
		Verbose:                    false,
	}
}

// LoopState holds the current state of the improvement loop.
type LoopState struct {
	// CurrentSpec is the specification being optimized.
	CurrentSpec *ir.Spec

	// CurrentCandidate is the current best candidate.
	CurrentCandidate json.RawMessage

	// CurrentMetrics are metrics for the current candidate.
	CurrentMetrics *metrics.MetricReport

	// BestCandidate is the best candidate found so far.
	BestCandidate json.RawMessage

	// BestMetrics are metrics for the best candidate.
	BestMetrics *metrics.MetricReport

	// Iteration is the current iteration number.
	Iteration int

	// StartTime when the loop started.
	StartTime time.Time

	// LastImprovement when the last improvement was found.
	LastImprovement time.Time

	// ConvergenceStatus holds the latest convergence check result.
	ConvergenceStatus *ConvergenceStatus
}

// LoopStats tracks statistics about the improvement loop.
type LoopStats struct {
	TotalIterations      int           `json:"total_iterations"`
	TotalCandidates      int           `json:"total_candidates"`
	SuccessfulProofs     int           `json:"successful_proofs"`
	FailedProofs         int           `json:"failed_proofs"`
	Improvements         int           `json:"improvements"`
	SafetyViolations     int           `json:"safety_violations"`
	CEGISRepairs         int           `json:"cegis_repairs"`
	KnowledgeReuses      int           `json:"knowledge_reuses"`
	LLMCandidates        int           `json:"llm_candidates"`
	LLMRepairs           int           `json:"llm_repairs"`
	RewriteCandidates    int           `json:"rewrite_candidates"`
	TotalDuration        time.Duration `json:"total_duration"`
	AverageIterationTime time.Duration `json:"average_iteration_time"`
}

// NewLoop creates a new improvement loop.
func NewLoop(verifier synthesis.Verifier, config LoopConfig) *Loop {
	loop := &Loop{
		Config:          config,
		Verifier:        verifier,
		RewriteEngine:   rewrite.NewEngine(),
		RepairEngine:    synthesis.NewRepairEngine(),
		SafetyChecker:   NewSafetyChecker(),
		UtilityFunction: NewUtilityFunction(),
		Evaluator:       metrics.NewEvaluator(),
		State:           &LoopState{},
	}

	// Initialize convergence detector if enabled
	if config.EnableConvergenceDetection {
		loop.ConvergenceDetector = NewConvergenceDetector(config.ConvergenceConfig)
	}

	return loop
}

// SetKnowledgeGraph sets the knowledge graph for proof reuse.
func (l *Loop) SetKnowledgeGraph(kg *knowledge.GraphStore) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.KnowledgeGraph = kg
}

// SetAuditTrail sets the audit trail for decision recording.
func (l *Loop) SetAuditTrail(at *audit.Trail) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.AuditTrail = at
}

// SetSimilarityCache sets the similarity cache for hint-based generation.
func (l *Loop) SetSimilarityCache(sc *cache.SimilarityCache) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.SimilarityCache = sc
}

// AddRuleSet adds a rewrite rule set.
func (l *Loop) AddRuleSet(rs *rewrite.RuleSet) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.RewriteEngine.AddRuleSet(rs)
}

// SetLLMGenerator sets the LLM generator for neuro-symbolic candidate generation.
func (l *Loop) SetLLMGenerator(gen *llm.Generator) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.LLMGenerator = gen
}

// SetProgressReporter sets the progress reporter for emitting loop events.
func (l *Loop) SetProgressReporter(reporter *ProgressReporter) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ProgressReporter = reporter
}

// Run executes the improvement loop.
func (l *Loop) Run(ctx context.Context, spec *ir.Spec, initialCandidate json.RawMessage) (*LoopResult, error) {
	l.mu.Lock()
	l.State = &LoopState{
		CurrentSpec:      spec,
		CurrentCandidate: initialCandidate,
		BestCandidate:    initialCandidate,
		StartTime:        time.Now(),
		LastImprovement:  time.Now(),
	}
	l.Stats = LoopStats{}
	l.mu.Unlock()

	// Apply timeout
	if l.Config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, l.Config.Timeout)
		defer cancel()
	}

	// Validate initial candidate
	initialResult, _, err := l.validateCandidate(ctx, initialCandidate)
	if err != nil {
		return nil, fmt.Errorf("validating initial candidate: %w", err)
	}

	l.mu.Lock()
	l.State.CurrentMetrics = initialResult
	l.State.BestMetrics = initialResult
	l.mu.Unlock()

	// Record initial state
	l.recordState("initial")

	// Reset convergence detector if enabled
	if l.ConvergenceDetector != nil {
		l.ConvergenceDetector.Reset()
	}

	// Main improvement loop
	for {
		select {
		case <-ctx.Done():
			return l.buildResult("timeout"), ctx.Err()
		default:
		}

		l.mu.RLock()
		iteration := l.State.Iteration
		l.mu.RUnlock()

		if iteration >= l.Config.MaxIterations {
			return l.buildResult("max_iterations"), nil
		}

		improved, err := l.runIteration(ctx)
		if err != nil {
			l.log("Iteration %d error: %v", iteration, err)
		}

		if improved && l.Config.StopOnFirstImprovement {
			return l.buildResult("improvement_found"), nil
		}

		// Check for convergence
		if l.Config.EnableConvergenceDetection && l.ConvergenceDetector != nil {
			status := l.ConvergenceDetector.Check()
			l.mu.Lock()
			l.State.ConvergenceStatus = &status
			l.mu.Unlock()

			if status.Converged {
				l.log("Convergence detected: %s (score: %.2f)", status.Reason, status.ConvergenceScore)
				return l.buildResult("converged_" + status.Reason), nil
			}
		}

		l.mu.Lock()
		l.State.Iteration++
		l.mu.Unlock()
	}
}

// runIteration executes a single improvement iteration.
func (l *Loop) runIteration(ctx context.Context) (bool, error) {
	iterStart := time.Now()

	// Apply iteration timeout
	iterCtx := ctx
	if l.Config.IterationTimeout > 0 {
		var cancel context.CancelFunc
		iterCtx, cancel = context.WithTimeout(ctx, l.Config.IterationTimeout)
		defer cancel()
	}

	l.mu.RLock()
	currentCandidate := l.State.CurrentCandidate
	currentMetrics := l.State.CurrentMetrics
	iteration := l.State.Iteration
	l.mu.RUnlock()

	l.log("Starting iteration %d", iteration)

	// Emit iteration start event
	if l.ProgressReporter != nil {
		l.ProgressReporter.EmitIterationStart(iteration)
	}

	// Generate candidate variants
	candidates := l.generateCandidatesWithContext(iterCtx, currentCandidate)
	l.log("Generated %d candidates", len(candidates))

	// Try knowledge reuse if enabled
	if l.Config.EnableKnowledgeReuse && l.KnowledgeGraph != nil {
		reusedCandidates := l.findReusableCandidates()
		candidates = append(candidates, reusedCandidates...)
		l.Stats.KnowledgeReuses += len(reusedCandidates)
	}

	improved := false
	var bestImprovement *CandidateResult

	// Evaluate candidates
candidateLoop:
	for i, candidate := range candidates {
		if i >= l.Config.MaxCandidatesPerIteration {
			break
		}

		select {
		case <-iterCtx.Done():
			l.log("Iteration timeout")
			break candidateLoop
		default:
		}

		result := l.evaluateCandidate(iterCtx, candidate, currentMetrics)
		l.Stats.TotalCandidates++

		if result.Success {
			l.Stats.SuccessfulProofs++
		} else {
			l.Stats.FailedProofs++

			// Try CEGIS repair if enabled
			if l.Config.EnableCEGIS && result.Diagnostics != nil {
				repaired := l.attemptRepair(iterCtx, candidate, result)
				if repaired != nil {
					result = repaired
					l.Stats.CEGISRepairs++
				}
			}
		}

		// Emit candidate evaluated event
		if l.ProgressReporter != nil {
			l.ProgressReporter.EmitCandidateEvaluated(iteration, result.Success, result.Utility)
		}

		// Check if this is an improvement
		if result.IsImprovement && result.SafetyCheck.Safe {
			if bestImprovement == nil || l.UtilityFunction.IsBetter(result.Metrics, bestImprovement.Metrics) {
				bestImprovement = result
				improved = true

				// Emit improvement found event
				if l.ProgressReporter != nil {
					l.ProgressReporter.EmitImprovementFound(iteration, result.Utility)
				}
			}
		}
	}

	// Accept best improvement if found
	if bestImprovement != nil {
		l.acceptCandidate(bestImprovement)
	}

	l.Stats.TotalIterations++
	iterDuration := time.Since(iterStart)
	l.Stats.TotalDuration += iterDuration

	if l.Stats.TotalIterations > 0 {
		l.Stats.AverageIterationTime = l.Stats.TotalDuration / time.Duration(l.Stats.TotalIterations)
	}

	// Record iteration for convergence detection
	if l.ConvergenceDetector != nil {
		l.mu.RLock()
		currentMetricsForCD := l.State.CurrentMetrics
		l.mu.RUnlock()

		// Collect candidate metrics for frontier tracking
		var candidateMetrics []*metrics.MetricReport
		if bestImprovement != nil && bestImprovement.Metrics != nil {
			candidateMetrics = append(candidateMetrics, bestImprovement.Metrics)
		}
		if currentMetricsForCD != nil {
			candidateMetrics = append(candidateMetrics, currentMetricsForCD)
		}

		utility := 0.0
		if currentMetricsForCD != nil {
			utility = l.UtilityFunction.Compute(currentMetricsForCD)
		}

		l.ConvergenceDetector.RecordIteration(currentMetricsForCD, candidateMetrics, utility)

		// Emit convergence check event
		if l.ProgressReporter != nil {
			status := l.ConvergenceDetector.Check()
			l.ProgressReporter.EmitConvergenceCheck(&status)
		}
	}

	// Emit iteration end event
	if l.ProgressReporter != nil {
		l.ProgressReporter.EmitIterationEnd(iteration, improved, iterDuration)
	}

	return improved, nil
}

// generateCandidates generates candidate variants using rewriting and/or LLM.
func (l *Loop) generateCandidates(base json.RawMessage) []json.RawMessage {
	return l.generateCandidatesWithContext(context.Background(), base)
}

// generateCandidatesWithContext generates candidates with context for LLM calls.
func (l *Loop) generateCandidatesWithContext(ctx context.Context, base json.RawMessage) []json.RawMessage {
	var result []json.RawMessage
	maxCandidates := l.Config.MaxCandidatesPerIteration * 2

	// Determine generation strategy
	useLLM := l.Config.EnableLLM && l.LLMGenerator != nil
	useRewrite := l.RewriteEngine != nil

	switch l.Config.LLMPriority {
	case "llm_first":
		if useLLM {
			llmCandidates := l.generateFromLLM(ctx, base)
			result = append(result, llmCandidates...)
			l.Stats.LLMCandidates += len(llmCandidates)
		}
		// Fallback to rewrite if not enough candidates
		if len(result) < maxCandidates/2 && useRewrite {
			rewriteCandidates := l.generateFromRewrite(base, maxCandidates-len(result))
			result = append(result, rewriteCandidates...)
			l.Stats.RewriteCandidates += len(rewriteCandidates)
		}

	case "rewrite_first":
		if useRewrite {
			rewriteCandidates := l.generateFromRewrite(base, maxCandidates)
			result = append(result, rewriteCandidates...)
			l.Stats.RewriteCandidates += len(rewriteCandidates)
		}
		// Use LLM for additional exploration
		if useLLM && len(result) > 0 {
			// Ask LLM for variants of the best rewrite candidates
			llmCandidates := l.generateFromLLM(ctx, base)
			result = append(result, llmCandidates...)
			l.Stats.LLMCandidates += len(llmCandidates)
		}

	case "combined":
		fallthrough
	default:
		// Use both in parallel and merge results
		if useLLM {
			llmCandidates := l.generateFromLLM(ctx, base)
			result = append(result, llmCandidates...)
			l.Stats.LLMCandidates += len(llmCandidates)
		}
		if useRewrite {
			rewriteCandidates := l.generateFromRewrite(base, maxCandidates/2)
			result = append(result, rewriteCandidates...)
			l.Stats.RewriteCandidates += len(rewriteCandidates)
		}
	}

	// Deduplicate candidates
	result = l.deduplicateCandidates(result)

	return result
}

// generateFromLLM generates candidates using the LLM.
func (l *Loop) generateFromLLM(ctx context.Context, base json.RawMessage) []json.RawMessage {
	if l.LLMGenerator == nil {
		return nil
	}

	l.mu.RLock()
	spec := l.State.CurrentSpec
	similarityCache := l.SimilarityCache
	l.mu.RUnlock()

	if spec == nil {
		return nil
	}

	// Try to get a similarity hint for better LLM guidance
	var hint *llm.SimilarityHint
	if similarityCache != nil {
		// Build IR JSON for similarity lookup
		irJSON := buildIRJSONForSimilarity(spec, base)
		if irJSON != nil {
			_, cacheHint := similarityCache.GetWithSimilarity(irJSON)
			if cacheHint != nil && cacheHint.Success {
				hint = convertToLLMHint(cacheHint)
				l.log("Found similar proof hint (%.0f%% match) with tactics: %v",
					cacheHint.Similarity*100, cacheHint.ProofTactics)
			}
		}
	}

	// Generate candidates, using hint if available
	var candidates []llm.GeneratedCandidate
	var err error
	if hint != nil {
		candidates, err = l.LLMGenerator.GenerateWithHint(ctx, spec, base, hint)
	} else {
		candidates, err = l.LLMGenerator.Generate(ctx, spec, base)
	}

	if err != nil {
		l.log("LLM generation error: %v", err)
		return nil
	}

	// Filter valid candidates and extract transforms
	validCandidates := llm.FilterValidCandidates(candidates)
	result := make([]json.RawMessage, len(validCandidates))
	for i, c := range validCandidates {
		result[i] = c.Transform
	}

	l.log("LLM generated %d valid candidates", len(result))
	return result
}

// buildIRJSONForSimilarity constructs IR JSON for similarity cache lookup.
func buildIRJSONForSimilarity(spec *ir.Spec, transform json.RawMessage) []byte {
	if spec == nil {
		return nil
	}

	doc := struct {
		Spec struct {
			Name   string          `json:"name"`
			State  string          `json:"state"`
			Inv    json.RawMessage `json:"inv"`
			Goal   json.RawMessage `json:"goal"`
			Step   json.RawMessage `json:"step"`
			Metric json.RawMessage `json:"metric"`
		} `json:"spec"`
		Transform json.RawMessage `json:"transform"`
	}{}

	doc.Spec.Name = spec.Name
	doc.Spec.State = spec.State
	doc.Spec.Inv = spec.Inv.Raw()
	doc.Spec.Goal = spec.Goal.Raw()
	doc.Spec.Step = spec.Step.Raw()
	doc.Spec.Metric = spec.Metric.Raw()
	doc.Transform = transform

	data, err := json.Marshal(doc)
	if err != nil {
		return nil
	}
	return data
}

// convertToLLMHint converts a cache.SimilarityHint to llm.SimilarityHint.
func convertToLLMHint(cacheHint *cache.SimilarityHint) *llm.SimilarityHint {
	if cacheHint == nil {
		return nil
	}
	return &llm.SimilarityHint{
		OriginalKey:  cacheHint.OriginalKey,
		Similarity:   cacheHint.Similarity,
		ProofTactics: cacheHint.ProofTactics,
		Success:      cacheHint.Success,
		SpecName:     cacheHint.SpecName,
	}
}

// generateFromRewrite generates candidates using the rewrite engine.
func (l *Loop) generateFromRewrite(base json.RawMessage, maxCount int) []json.RawMessage {
	candidates, err := l.RewriteEngine.GenerateCandidates(base, maxCount)
	if err != nil {
		l.log("Rewrite generation error: %v", err)
		return nil
	}

	result := make([]json.RawMessage, len(candidates))
	for i, c := range candidates {
		result[i] = c.Transform
	}
	return result
}

// deduplicateCandidates removes duplicate candidates.
func (l *Loop) deduplicateCandidates(candidates []json.RawMessage) []json.RawMessage {
	seen := make(map[string]bool)
	var result []json.RawMessage

	for _, c := range candidates {
		key := string(c)
		if !seen[key] {
			seen[key] = true
			result = append(result, c)
		}
	}

	return result
}

// findReusableCandidates searches the knowledge graph for similar proofs.
func (l *Loop) findReusableCandidates() []json.RawMessage {
	if l.KnowledgeGraph == nil {
		return nil
	}

	l.mu.RLock()
	spec := l.State.CurrentSpec
	l.mu.RUnlock()

	if spec == nil {
		return nil
	}

	// Search for similar specs
	query := knowledge.NewQuery(l.KnowledgeGraph)
	specContent := &knowledge.SpecContent{
		State: spec.State,
		// Could also include serialized IR fields
	}

	results := query.FindProofsForSpec(specContent, 5)

	var candidates []json.RawMessage
	seen := make(map[string]bool)
	for _, r := range results {
		if r.Node == nil || r.Node.Type != knowledge.NodeProof {
			continue
		}

		// Prefer explicit dependency edges to candidates.
		edges := l.KnowledgeGraph.GetOutgoingEdges(r.Node.ID)
		candidateIDs := make([]string, 0)
		for _, edge := range edges {
			if edge.Type == knowledge.EdgeDependsOn {
				candidateIDs = append(candidateIDs, edge.ToID)
				continue
			}
			if edge.Type == knowledge.EdgeProves {
				if candidateID, ok := edge.Metadata["candidate_id"].(string); ok {
					candidateIDs = append(candidateIDs, candidateID)
				}
			}
		}

		for _, candidateID := range candidateIDs {
			if seen[candidateID] {
				continue
			}
			node := l.KnowledgeGraph.GetNode(candidateID)
			if node == nil || node.Type != knowledge.NodeCandidate {
				continue
			}
			var content knowledge.CandidateContent
			if err := node.GetContent(&content); err == nil {
				candidates = append(candidates, content.Transform)
				seen[candidateID] = true
			}
		}
	}

	return candidates
}

// CandidateResult contains the result of evaluating a candidate.
type CandidateResult struct {
	Candidate     json.RawMessage
	Success       bool
	Metrics       *metrics.MetricReport
	Diagnostics   interface{} // []lean.EnhancedDiagnostic
	SafetyCheck   *CheckResult
	IsImprovement bool
	Utility       float64
}

// evaluateCandidate evaluates a single candidate.
func (l *Loop) evaluateCandidate(ctx context.Context, candidate json.RawMessage, baseline *metrics.MetricReport) *CandidateResult {
	result := &CandidateResult{
		Candidate: candidate,
	}

	// Validate the candidate
	validateResult, diagnostics, err := l.validateCandidate(ctx, candidate)
	if err != nil {
		return result
	}

	result.Metrics = validateResult
	result.Success = validateResult.ProofSuccess
	result.Diagnostics = diagnostics

	// Check safety invariants
	l.mu.RLock()
	beforeState := &SafetyState{
		Candidate: l.State.CurrentCandidate,
		Metrics:   l.State.CurrentMetrics,
	}
	l.mu.RUnlock()

	afterState := &SafetyState{
		Candidate: candidate,
		Metrics:   validateResult,
	}

	result.SafetyCheck = l.SafetyChecker.Check(beforeState, afterState)

	if !result.SafetyCheck.Safe {
		l.Stats.SafetyViolations++
		return result
	}

	// Compute utility and check for improvement
	result.Utility = l.UtilityFunction.Compute(validateResult)

	if baseline != nil {
		baselineUtility := l.UtilityFunction.Compute(baseline)
		result.IsImprovement = result.Utility > baselineUtility+l.Config.ImprovementThreshold
	} else {
		result.IsImprovement = result.Success
	}

	return result
}

// validateCandidate runs verification on a candidate.
func (l *Loop) validateCandidate(ctx context.Context, candidate json.RawMessage) (*metrics.MetricReport, []lean.EnhancedDiagnostic, error) {
	l.mu.RLock()
	spec := l.State.CurrentSpec
	l.mu.RUnlock()

	verifyResult, err := l.Verifier.Verify(ctx, spec, candidate)
	if err != nil {
		return nil, nil, err
	}

	report := metrics.NewMetricReport()
	report.ProofSuccess = verifyResult.Success
	report.SetDuration(verifyResult.Duration)

	return report, verifyResult.Diagnostics, nil
}

// attemptRepair tries to repair a failed candidate using CEGIS and/or LLM.
func (l *Loop) attemptRepair(ctx context.Context, candidate json.RawMessage, failedResult *CandidateResult) *CandidateResult {
	l.mu.RLock()
	baseline := l.State.CurrentMetrics
	spec := l.State.CurrentSpec
	l.mu.RUnlock()

	var diagnostics []lean.EnhancedDiagnostic
	if failedResult.Diagnostics != nil {
		if d, ok := failedResult.Diagnostics.([]lean.EnhancedDiagnostic); ok {
			diagnostics = d
		}
	}

	// Try LLM repair first if enabled
	if l.Config.EnableLLM && l.LLMGenerator != nil && spec != nil {
		repairCandidates, err := l.LLMGenerator.Repair(ctx, spec, candidate, diagnostics)
		if err == nil && len(repairCandidates) > 0 {
			for _, rc := range repairCandidates {
				result := l.evaluateCandidate(ctx, rc.Transform, baseline)
				if result.Success && result.SafetyCheck.Safe {
					l.log("LLM repair successful")
					l.Stats.LLMRepairs++
					return result
				}
			}
		}
	}

	// Fallback to CEGIS repair
	repairs := l.RepairEngine.GenerateRepairs(candidate, diagnostics)

	for _, repair := range repairs {
		repairedCandidate := repair.Apply(candidate)

		result := l.evaluateCandidate(ctx, repairedCandidate, baseline)
		if result.Success && result.SafetyCheck.Safe {
			l.log("CEGIS repair successful: %s", repair.Name)
			return result
		}
	}

	return nil
}

// acceptCandidate accepts an improved candidate.
func (l *Loop) acceptCandidate(result *CandidateResult) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.State.CurrentCandidate = result.Candidate
	l.State.CurrentMetrics = result.Metrics

	// Update best if this is the best so far
	if l.State.BestMetrics == nil || l.UtilityFunction.IsBetter(result.Metrics, l.State.BestMetrics) {
		l.State.BestCandidate = result.Candidate
		l.State.BestMetrics = result.Metrics
		l.State.LastImprovement = time.Now()
		l.Stats.Improvements++
	}

	// Record in audit trail
	if l.AuditTrail != nil {
		l.AuditTrail.RecordProofDecision(true, "improvement_accepted", map[string]interface{}{
			"utility":   result.Utility,
			"iteration": l.State.Iteration,
		})
	}

	// Record safety state
	l.SafetyChecker.RecordState(&SafetyState{
		Candidate: result.Candidate,
		Metrics:   result.Metrics,
		Timestamp: time.Now(),
	}, "accepted_improvement")

	l.log("Accepted improvement (utility: %.4f)", result.Utility)
}

// recordState records the current state.
func (l *Loop) recordState(reason string) {
	l.mu.RLock()
	state := &SafetyState{
		Candidate: l.State.CurrentCandidate,
		Metrics:   l.State.CurrentMetrics,
		Timestamp: time.Now(),
	}
	l.mu.RUnlock()

	l.SafetyChecker.RecordState(state, reason)
}

// LoopResult contains the result of the improvement loop.
type LoopResult struct {
	// Success indicates if any improvement was found.
	Success bool `json:"success"`

	// Reason explains why the loop terminated.
	Reason string `json:"reason"`

	// InitialCandidate is the starting candidate.
	InitialCandidate json.RawMessage `json:"initial_candidate"`

	// FinalCandidate is the best candidate found.
	FinalCandidate json.RawMessage `json:"final_candidate"`

	// InitialMetrics for the initial candidate.
	InitialMetrics *metrics.MetricReport `json:"initial_metrics"`

	// FinalMetrics for the best candidate.
	FinalMetrics *metrics.MetricReport `json:"final_metrics"`

	// Improvement is the utility improvement achieved.
	Improvement float64 `json:"improvement"`

	// Stats contains loop statistics.
	Stats LoopStats `json:"stats"`

	// Duration is the total time spent.
	Duration time.Duration `json:"duration"`

	// ConvergenceStatus contains convergence detection info (if enabled).
	ConvergenceStatus *ConvergenceStatus `json:"convergence_status,omitempty"`
}

// buildResult constructs the final loop result.
func (l *Loop) buildResult(reason string) *LoopResult {
	l.mu.RLock()
	defer l.mu.RUnlock()

	result := &LoopResult{
		Reason:            reason,
		FinalCandidate:    l.State.BestCandidate,
		FinalMetrics:      l.State.BestMetrics,
		Stats:             l.Stats,
		Duration:          time.Since(l.State.StartTime),
		ConvergenceStatus: l.State.ConvergenceStatus,
	}

	result.Success = l.Stats.Improvements > 0

	if l.State.BestMetrics != nil {
		result.Improvement = l.UtilityFunction.Compute(l.State.BestMetrics)
	}

	return result
}

// log outputs a log message if verbose mode is enabled.
func (l *Loop) log(format string, args ...interface{}) {
	if l.Config.Verbose {
		fmt.Printf("[improvement] "+format+"\n", args...)
	}
}

// GetStats returns current statistics.
func (l *Loop) GetStats() LoopStats {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.Stats
}

// GetState returns current state (copy).
func (l *Loop) GetState() *LoopState {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return &LoopState{
		CurrentSpec:       l.State.CurrentSpec,
		CurrentCandidate:  l.State.CurrentCandidate,
		CurrentMetrics:    l.State.CurrentMetrics,
		BestCandidate:     l.State.BestCandidate,
		BestMetrics:       l.State.BestMetrics,
		Iteration:         l.State.Iteration,
		StartTime:         l.State.StartTime,
		LastImprovement:   l.State.LastImprovement,
		ConvergenceStatus: l.State.ConvergenceStatus,
	}
}

// GetConvergenceStatus returns the current convergence status.
func (l *Loop) GetConvergenceStatus() *ConvergenceStatus {
	if l.ConvergenceDetector == nil {
		return nil
	}
	status := l.ConvergenceDetector.Check()
	return &status
}

// SetConvergenceConfig updates the convergence configuration.
func (l *Loop) SetConvergenceConfig(config ConvergenceConfig) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Config.ConvergenceConfig = config
	if l.ConvergenceDetector != nil {
		l.ConvergenceDetector.SetConfig(config)
	}
}
