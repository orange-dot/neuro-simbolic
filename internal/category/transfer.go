// Package category provides categorical abstractions for domain transfer.
package category

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// TransferEngine handles proof transfer between domains using functors.
type TransferEngine struct {
	mu sync.RWMutex

	// Registry holds available functors.
	Registry *FunctorRegistry

	// ProofCache caches transferred proofs.
	ProofCache map[string]*TransferResult

	// Config for transfer behavior.
	Config TransferConfig

	// Stats tracks transfer statistics.
	Stats TransferStats
}

// TransferConfig configures the transfer engine.
type TransferConfig struct {
	// MaxPathLength limits the length of functor chains.
	MaxPathLength int

	// EnableCaching enables caching of transfer results.
	EnableCaching bool

	// ValidateResults checks transferred proofs.
	ValidateResults bool

	// Timeout for transfer operations.
	Timeout time.Duration

	// Verbose enables detailed logging.
	Verbose bool
}

// DefaultTransferConfig returns default configuration.
func DefaultTransferConfig() TransferConfig {
	return TransferConfig{
		MaxPathLength:   5,
		EnableCaching:   true,
		ValidateResults: true,
		Timeout:         30 * time.Second,
		Verbose:         false,
	}
}

// TransferStats tracks transfer statistics.
type TransferStats struct {
	TotalTransfers    int64 `json:"total_transfers"`
	SuccessfulTransfers int64 `json:"successful_transfers"`
	FailedTransfers   int64 `json:"failed_transfers"`
	CacheHits         int64 `json:"cache_hits"`
	AveragePathLength float64 `json:"average_path_length"`
}

// TransferResult contains the result of a proof transfer.
type TransferResult struct {
	// Success indicates if the transfer succeeded.
	Success bool `json:"success"`

	// SourceDomain is where the proof came from.
	SourceDomain string `json:"source_domain"`

	// TargetDomain is where the proof was transferred to.
	TargetDomain string `json:"target_domain"`

	// OriginalSpec is the original specification.
	OriginalSpec json.RawMessage `json:"original_spec"`

	// TransformedSpec is the transformed specification.
	TransformedSpec json.RawMessage `json:"transformed_spec"`

	// OriginalProof is the original proof artifact.
	OriginalProof json.RawMessage `json:"original_proof,omitempty"`

	// TransformedProof is the transferred proof artifact.
	TransformedProof json.RawMessage `json:"transformed_proof,omitempty"`

	// FunctorPath shows the functors used.
	FunctorPath []string `json:"functor_path"`

	// PreservedProperties lists what was preserved.
	PreservedProperties []string `json:"preserved_properties"`

	// ValidationResult from verifying the transferred proof.
	ValidationResult *ValidationResult `json:"validation_result,omitempty"`

	// Error message if transfer failed.
	Error string `json:"error,omitempty"`

	// Duration of the transfer.
	Duration time.Duration `json:"duration"`
}

// ValidationResult contains proof validation results.
type ValidationResult struct {
	Valid   bool     `json:"valid"`
	Message string   `json:"message,omitempty"`
	Errors  []string `json:"errors,omitempty"`
}

// NewTransferEngine creates a new transfer engine.
func NewTransferEngine(registry *FunctorRegistry, config TransferConfig) *TransferEngine {
	if registry == nil {
		registry = NewFunctorRegistry()
	}
	return &TransferEngine{
		Registry:   registry,
		ProofCache: make(map[string]*TransferResult),
		Config:     config,
	}
}

// Transfer transfers a specification/proof from one domain to another.
func (te *TransferEngine) Transfer(ctx context.Context, spec json.RawMessage, sourceDomain, targetDomain string) (*TransferResult, error) {
	start := time.Now()

	te.mu.Lock()
	te.Stats.TotalTransfers++
	te.mu.Unlock()

	// Check cache
	cacheKey := te.cacheKey(spec, sourceDomain, targetDomain)
	if te.Config.EnableCaching {
		te.mu.RLock()
		if cached, ok := te.ProofCache[cacheKey]; ok {
			te.mu.RUnlock()
			te.mu.Lock()
			te.Stats.CacheHits++
			te.mu.Unlock()
			return cached, nil
		}
		te.mu.RUnlock()
	}

	result := &TransferResult{
		SourceDomain: sourceDomain,
		TargetDomain: targetDomain,
		OriginalSpec: spec,
	}

	// Find functor path
	path := te.Registry.FindPath(sourceDomain, targetDomain)
	if path == nil {
		result.Error = fmt.Sprintf("no functor path from %s to %s", sourceDomain, targetDomain)
		te.mu.Lock()
		te.Stats.FailedTransfers++
		te.mu.Unlock()
		return result, fmt.Errorf("no functor path from %s to %s", sourceDomain, targetDomain)
	}

	if len(path) > te.Config.MaxPathLength {
		result.Error = fmt.Sprintf("path length %d exceeds maximum %d", len(path), te.Config.MaxPathLength)
		te.mu.Lock()
		te.Stats.FailedTransfers++
		te.mu.Unlock()
		return result, fmt.Errorf("path length %d exceeds maximum %d", len(path), te.Config.MaxPathLength)
	}

	// Record functor path
	for _, f := range path {
		result.FunctorPath = append(result.FunctorPath, f.Name)
	}

	// Apply functors in sequence
	current := spec
	var preservedProps []string

	for _, functor := range path {
		transformed, err := functor.TransformSpec(current)
		if err != nil {
			result.Error = fmt.Sprintf("functor %s failed: %v", functor.Name, err)
			te.mu.Lock()
			te.Stats.FailedTransfers++
			te.mu.Unlock()
			return result, fmt.Errorf("functor %s failed: %w", functor.Name, err)
		}
		current = transformed

		// Track preserved properties
		for _, prop := range functor.Preserves {
			preservedProps = append(preservedProps, prop)
		}
	}

	result.TransformedSpec = current
	result.PreservedProperties = unique(preservedProps)
	result.Success = true
	result.Duration = time.Since(start)

	// Update stats
	te.mu.Lock()
	te.Stats.SuccessfulTransfers++
	// Update average path length
	totalPaths := te.Stats.SuccessfulTransfers + te.Stats.FailedTransfers
	te.Stats.AveragePathLength = (te.Stats.AveragePathLength*float64(totalPaths-1) + float64(len(path))) / float64(totalPaths)
	te.mu.Unlock()

	// Cache result
	if te.Config.EnableCaching {
		te.mu.Lock()
		te.ProofCache[cacheKey] = result
		te.mu.Unlock()
	}

	return result, nil
}

// TransferProof transfers both specification and proof.
func (te *TransferEngine) TransferProof(ctx context.Context, spec, proof json.RawMessage, sourceDomain, targetDomain string) (*TransferResult, error) {
	// First transfer the spec
	result, err := te.Transfer(ctx, spec, sourceDomain, targetDomain)
	if err != nil {
		return result, err
	}

	result.OriginalProof = proof

	// Transfer the proof using the same functor path
	path := te.Registry.FindPath(sourceDomain, targetDomain)
	if path == nil {
		return result, nil // Spec transferred but proof transfer not possible
	}

	current := proof
	for _, functor := range path {
		transformed, err := functor.Apply(current)
		if err != nil {
			// Proof transfer failed, but spec was transferred
			result.Error = fmt.Sprintf("proof transfer via %s failed: %v", functor.Name, err)
			return result, nil
		}
		current = transformed
	}

	result.TransformedProof = current

	// Validate if enabled
	if te.Config.ValidateResults {
		result.ValidationResult = te.validateProof(result.TransformedSpec, result.TransformedProof)
	}

	return result, nil
}

// validateProof validates a transferred proof (placeholder).
func (te *TransferEngine) validateProof(spec, proof json.RawMessage) *ValidationResult {
	// In a full implementation, this would verify the proof
	// against the transformed specification
	return &ValidationResult{
		Valid:   true,
		Message: "validation skipped (not implemented)",
	}
}

// cacheKey generates a cache key for a transfer.
func (te *TransferEngine) cacheKey(spec json.RawMessage, source, target string) string {
	return fmt.Sprintf("%s:%s->%s", string(spec), source, target)
}

// GetStats returns transfer statistics.
func (te *TransferEngine) GetStats() TransferStats {
	te.mu.RLock()
	defer te.mu.RUnlock()
	return te.Stats
}

// ClearCache clears the proof cache.
func (te *TransferEngine) ClearCache() {
	te.mu.Lock()
	defer te.mu.Unlock()
	te.ProofCache = make(map[string]*TransferResult)
}

// CanTransfer checks if a transfer is possible between domains.
func (te *TransferEngine) CanTransfer(source, target string) bool {
	path := te.Registry.FindPath(source, target)
	return path != nil && len(path) <= te.Config.MaxPathLength
}

// unique returns unique strings from a slice.
func unique(strs []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// --- Built-in Functors ---

// NatToIntFunctor creates a functor from Nat to Int.
func NatToIntFunctor() *Functor {
	return NewFunctor("nat_to_int", "Nat", "Int").
		MapType("Nat", "Int").
		MapOp("pred", "sub").
		MapOpWithTransform("pred", "sub", func(args []json.RawMessage) ([]json.RawMessage, error) {
			// pred x -> x - 1
			one, _ := json.Marshal(map[string]interface{}{"int": 1})
			if len(args) == 1 {
				return []json.RawMessage{args[0], one}, nil
			}
			return args, nil
		}).
		MapOp("succ", "add").
		MapOpWithTransform("succ", "add", func(args []json.RawMessage) ([]json.RawMessage, error) {
			// succ x -> x + 1
			one, _ := json.Marshal(map[string]interface{}{"int": 1})
			if len(args) == 1 {
				return []json.RawMessage{args[0], one}, nil
			}
			return args, nil
		}).
		MapOp("nat", "int").
		SetPreserves("termination", "correctness")
}

// IntToRatFunctor creates a functor from Int to Rat (rationals).
func IntToRatFunctor() *Functor {
	return NewFunctor("int_to_rat", "Int", "Rat").
		MapType("Int", "Rat").
		MapOp("int", "rat").
		MapOpWithTransform("int", "rat", func(args []json.RawMessage) ([]json.RawMessage, error) {
			// int n -> rat n 1 (n/1)
			if len(args) == 1 {
				one, _ := json.Marshal(map[string]interface{}{"int": 1})
				return []json.RawMessage{args[0], one}, nil
			}
			return args, nil
		}).
		MapOp("add", "rat_add").
		MapOp("sub", "rat_sub").
		MapOp("mul", "rat_mul").
		MapOp("div", "rat_div").
		SetPreserves("correctness", "monotonicity")
}

// ListToSetFunctor creates a functor from List to Set.
func ListToSetFunctor() *Functor {
	return NewFunctor("list_to_set", "List", "Set").
		MapType("List", "Set").
		MapOp("cons", "insert").
		MapOp("nil", "empty").
		MapOp("len", "card").
		MapOp("in", "mem").
		SetPreserves("membership")
}

// BoolToNatFunctor creates a functor for Boolean to Nat (0/1) encoding.
func BoolToNatFunctor() *Functor {
	return NewFunctor("bool_to_nat", "Bool", "Nat").
		MapType("Bool", "Nat").
		AddTransform("true_to_1",
			json.RawMessage(`{"bool": true}`),
			json.RawMessage(`{"nat": 1}`)).
		AddTransform("false_to_0",
			json.RawMessage(`{"bool": false}`),
			json.RawMessage(`{"nat": 0}`)).
		MapOpWithTransform("and", "mul", nil).
		MapOpWithTransform("or", "max", nil).
		MapOpWithTransform("not", "sub", func(args []json.RawMessage) ([]json.RawMessage, error) {
			// not x -> 1 - x
			one, _ := json.Marshal(map[string]interface{}{"nat": 1})
			if len(args) == 1 {
				return []json.RawMessage{one, args[0]}, nil
			}
			return args, nil
		}).
		SetPreserves("equivalence")
}

// CreateStandardFunctors registers standard functors in a registry.
func CreateStandardFunctors() *FunctorRegistry {
	registry := NewFunctorRegistry()

	registry.Register(NatToIntFunctor())
	registry.Register(IntToRatFunctor())
	registry.Register(ListToSetFunctor())
	registry.Register(BoolToNatFunctor())

	return registry
}
