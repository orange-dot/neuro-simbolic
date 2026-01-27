package evolution

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/knowledge"
	"github.com/neurosymbolic/validator/internal/sketch"
	"github.com/neurosymbolic/validator/internal/verify"
)

// FitnessEvaluator evaluates variants by running formal verification.
type FitnessEvaluator struct {
	// Validator runs Lean proofs
	Validator Validator

	// SpecSuite is the set of specifications to test against
	SpecSuite []*ir.Spec

	// NoveltyWeight controls the novelty component in utility
	NoveltyWeight float64

	// MinDifficulty is the minimum proof difficulty to count
	MinDifficulty float64

	// Timeout for evaluation
	Timeout time.Duration

	// ParentCertificates maps parent IDs to their proof certificates
	ParentCertificates map[string][]*verify.ProofCertificate

	// TemplateRegistry for computing empirical confidence scores
	TemplateRegistry *sketch.Registry

	mu sync.RWMutex
}

// Validator interface for running formal verification.
type Validator interface {
	// Validate runs the improvement loop and returns verification results
	Validate(ctx context.Context, spec *ir.Spec, config *VariantConfig) (*ValidationResult, error)
}

// VariantConfig contains configuration for running a variant's improvement loop.
type VariantConfig struct {
	MaxIterations        int
	MaxCandidatesPerIter int
	ImprovementThreshold float64
	EnableCEGIS          bool
	EnableKnowledgeReuse bool
	EnableLLM            bool
	LLMPriority          string
	Timeout              time.Duration
}

// ValidationResult captures the outcome of validation.
type ValidationResult struct {
	Success       bool
	ProofArtifact []byte
	ProofSteps    int
	Complexity    int
	Duration      time.Duration
	LeanVersion   string
	LeanOutput    string
	Candidate     json.RawMessage
}

// NewFitnessEvaluator creates a new evaluator.
func NewFitnessEvaluator(validator Validator, specs []*ir.Spec) *FitnessEvaluator {
	return &FitnessEvaluator{
		Validator:          validator,
		SpecSuite:          specs,
		NoveltyWeight:      0.2,
		MinDifficulty:      10,
		Timeout:            10 * time.Minute,
		ParentCertificates: make(map[string][]*verify.ProofCertificate),
		TemplateRegistry:   sketch.NewRegistry(),
	}
}

// Evaluate computes the verified fitness for a variant.
func (e *FitnessEvaluator) Evaluate(ctx context.Context, v *AgentVariant) (*VerifiedFitness, error) {
	startTime := time.Now()

	// Create evaluation context with timeout
	evalCtx, cancel := context.WithTimeout(ctx, e.Timeout)
	defer cancel()

	// Build variant config from genome
	config := e.buildConfig(v)

	// Create certificate bundle
	bundle := verify.NewCertificateBundle(v.ID, v.Generation)

	// Collect parent certificates for novelty comparison
	parentCerts := e.collectParentCertificates(v.ParentIDs)

	// Evaluate against each spec
evalLoop:
	for _, spec := range e.SpecSuite {
		select {
		case <-evalCtx.Done():
			// Timeout - return partial results
			break evalLoop
		default:
		}

		result, err := e.Validator.Validate(evalCtx, spec, config)
		if err != nil {
			// Record failure but continue
			cert := &verify.ProofCertificate{
				SpecHash:   hashSpec(spec),
				Success:    false,
				Timestamp:  time.Now(),
				LeanOutput: err.Error(),
			}
			bundle.AddCertificate(cert)
			continue
		}

		// Create proof certificate
		specJSON, _ := json.Marshal(spec)
		cert := verify.NewProofCertificate(specJSON, result.Candidate, result.ProofArtifact)
		cert.Success = result.Success
		cert.LeanVersion = result.LeanVersion
		cert.Duration = result.Duration
		cert.ProofSteps = result.ProofSteps
		cert.Complexity = result.Complexity
		cert.LeanOutput = result.LeanOutput

		bundle.AddCertificate(cert)

		// Check for novel capability
		if result.Success && e.isNovelCapability(cert, parentCerts) {
			capProof := verify.NewCapabilityProof(
				fmt.Sprintf("proof_%s", spec.Name),
				fmt.Sprintf("Successfully proved %s", spec.Name),
				cert,
			)
			capProof.DifficultyScore = float64(cert.Complexity)
			bundle.AddCapabilityProof(capProof)
		}
	}

	// Compute fitness from bundle
	fitness := e.computeFitness(bundle)
	fitness.TotalEvaluationTime = time.Since(startTime)
	fitness.EvaluatedAt = time.Now()

	// Compute EmpiricalScore using template matching confidence
	// This is distinct from formal verification to enable anti-hack rule 2
	fitness.EmpiricalScore = e.computeEmpiricalScore(bundle, e.SpecSuite)

	// Compute verified utility
	fitness.ComputeVerifiedUtility(e.NoveltyWeight)

	return fitness, nil
}

func (e *FitnessEvaluator) buildConfig(v *AgentVariant) *VariantConfig {
	return &VariantConfig{
		MaxIterations:        v.LoopConfig.MaxIterations,
		MaxCandidatesPerIter: v.LoopConfig.MaxCandidatesPerIter,
		ImprovementThreshold: v.LoopConfig.ImprovementThreshold,
		EnableCEGIS:          v.LoopConfig.EnableCEGIS,
		EnableKnowledgeReuse: v.LoopConfig.EnableKnowledgeReuse,
		EnableLLM:            v.LoopConfig.EnableLLM,
		LLMPriority:          v.LoopConfig.LLMPriority,
		Timeout:              time.Duration(v.LoopConfig.TimeoutSeconds) * time.Second,
	}
}

func (e *FitnessEvaluator) collectParentCertificates(parentIDs []string) []*verify.ProofCertificate {
	var certs []*verify.ProofCertificate
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, pid := range parentIDs {
		if parentCerts, ok := e.ParentCertificates[pid]; ok {
			certs = append(certs, parentCerts...)
		}
	}
	return certs
}

func (e *FitnessEvaluator) isNovelCapability(cert *verify.ProofCertificate, parentCerts []*verify.ProofCertificate) bool {
	if !cert.Success {
		return false
	}

	// Check if this spec was successfully proven by any parent
	for _, pc := range parentCerts {
		if pc.SpecHash == cert.SpecHash && pc.Success {
			return false // Parents could prove this too
		}
	}

	// Check minimum difficulty
	if float64(cert.Complexity) < e.MinDifficulty {
		return false // Too trivial
	}

	return true
}

func (e *FitnessEvaluator) computeFitness(bundle *verify.CertificateBundle) *VerifiedFitness {
	fitness := &VerifiedFitness{
		ProofSuccessRate: bundle.SuccessRate(),
		SuccessProofs:    make([]*verify.ProofCertificate, 0),
		CapabilityProofs: bundle.CapabilityProofs,
	}

	// Collect successful proofs
	totalSteps := 0
	totalComplexity := 0
	var totalTime time.Duration
	successCount := 0

	for _, cert := range bundle.Certificates {
		if cert.Success {
			fitness.SuccessProofs = append(fitness.SuccessProofs, cert)
			totalSteps += cert.ProofSteps
			totalComplexity += cert.Complexity
			totalTime += cert.Duration
			successCount++
		}
	}

	if successCount > 0 {
		fitness.AvgProofComplexity = float64(totalComplexity) / float64(successCount)
		fitness.AvgProofTime = totalTime / time.Duration(successCount)
	}

	// Compute novelty score based on novel capabilities
	if len(bundle.CapabilityProofs) > 0 {
		novelCount := 0
		for _, cp := range bundle.CapabilityProofs {
			if cp.IsNovel() {
				novelCount++
			}
		}
		proofNovelty := float64(novelCount) / float64(len(bundle.CapabilityProofs))
		fitness.ProofNoveltyScore = proofNovelty
		// Maintain backward compatibility
		fitness.NoveltyScore = proofNovelty
	}

	return fitness
}

// RegisterParentCertificates stores a variant's certificates for novelty comparison.
func (e *FitnessEvaluator) RegisterParentCertificates(variantID string, certs []*verify.ProofCertificate) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ParentCertificates[variantID] = certs
}

func hashSpec(spec *ir.Spec) string {
	data, _ := json.Marshal(spec)
	return verify.HashData(data)
}

// computeEmpiricalScore calculates empirical confidence using template matching.
// This provides an independent signal from formal verification for anti-hack detection.
// The empirical score is computed for ALL specs (not just successful proofs) to allow
// detection of empirical >> formal gaming where templates match but proofs fail.
func (e *FitnessEvaluator) computeEmpiricalScore(bundle *verify.CertificateBundle, specs []*ir.Spec) float64 {
	if len(specs) == 0 {
		return 0.0
	}

	totalConfidence := 0.0
	for i, spec := range specs {
		// Convert spec to SpecContent for template matching
		specContent := &knowledge.SpecContent{
			State: spec.State,
		}
		// Extract raw JSON from expressions
		if raw := spec.Inv.Raw(); raw != nil {
			specContent.Inv = raw
		}
		if raw := spec.Goal.Raw(); raw != nil {
			specContent.Goal = raw
		}
		if raw := spec.Step.Raw(); raw != nil {
			specContent.Step = raw
		}
		if raw := spec.Metric.Raw(); raw != nil {
			specContent.Metric = raw
		}

		// Get template matches - this is independent of formal verification
		matches := e.TemplateRegistry.Match(specContent)

		// Get proof success status if available
		proofSuccess := false
		if i < len(bundle.Certificates) {
			proofSuccess = bundle.Certificates[i].Success
		}

		if len(matches) > 0 {
			baseConfidence := matches[0].Confidence
			if proofSuccess {
				// Full confidence for successful proofs
				totalConfidence += baseConfidence
			} else {
				// Reduced weight for failed proofs (template matched but proof failed)
				// This allows empirical > formal when templates match but proofs don't
				totalConfidence += baseConfidence * 0.4
			}
		} else {
			// No template match - base confidence
			if proofSuccess {
				totalConfidence += 0.5
			} else {
				totalConfidence += 0.2 // Lower base for failed unknown patterns
			}
		}
	}

	return totalConfidence / float64(len(specs))
}
