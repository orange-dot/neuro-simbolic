// Package improvement provides the self-improvement loop with safety guarantees.
package improvement

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"

	"github.com/neurosymbolic/validator/internal/metrics"
)

// ConvergenceDetector tracks loop convergence using multiple signals.
type ConvergenceDetector struct {
	mu sync.RWMutex

	// Configuration
	config ConvergenceConfig

	// State tracking
	frontierHistory    [][]*metrics.MetricReport
	improvementHistory []float64
	stateHashes        []string
	iterationsSinceImprovement int
	lastUtility        float64

	// Evaluator for Pareto comparisons
	evaluator *metrics.Evaluator
}

// ConvergenceConfig configures convergence detection.
type ConvergenceConfig struct {
	// WindowSize is the number of iterations to track for history.
	WindowSize int

	// StabilityThreshold is iterations frontier must be stable to declare convergence.
	StabilityThreshold int

	// MinImprovement is the minimum utility delta to count as improvement.
	MinImprovement float64

	// MaxIterationsWithoutImprovement triggers convergence if no improvement for this many iterations.
	MaxIterationsWithoutImprovement int

	// OscillationWindow is how many states to check for cycles.
	OscillationWindow int

	// EnableFrontierTracking enables Pareto frontier stability detection.
	EnableFrontierTracking bool

	// EnableOscillationDetection enables state cycle detection.
	EnableOscillationDetection bool
}

// DefaultConvergenceConfig returns default convergence configuration.
func DefaultConvergenceConfig() ConvergenceConfig {
	return ConvergenceConfig{
		WindowSize:                      20,
		StabilityThreshold:              5,
		MinImprovement:                  0.001,
		MaxIterationsWithoutImprovement: 10,
		OscillationWindow:               10,
		EnableFrontierTracking:          true,
		EnableOscillationDetection:      true,
	}
}

// ConvergenceStatus represents the current convergence state.
type ConvergenceStatus struct {
	// Converged indicates if the loop has converged.
	Converged bool `json:"converged"`

	// Reason explains why convergence was detected (or empty if not converged).
	Reason string `json:"reason,omitempty"`

	// ConvergenceScore is a 0.0-1.0 measure of how close to convergence (1.0 = converged).
	ConvergenceScore float64 `json:"convergence_score"`

	// IterationsSinceImprovement counts iterations without meaningful improvement.
	IterationsSinceImprovement int `json:"iterations_since_improvement"`

	// FrontierStableFor counts iterations the Pareto frontier has been stable.
	FrontierStableFor int `json:"frontier_stable_for"`

	// OscillationDetected indicates if state cycling was detected.
	OscillationDetected bool `json:"oscillation_detected,omitempty"`

	// AverageImprovement is the recent average improvement rate.
	AverageImprovement float64 `json:"average_improvement"`
}

// NewConvergenceDetector creates a new convergence detector.
func NewConvergenceDetector(config ConvergenceConfig) *ConvergenceDetector {
	return &ConvergenceDetector{
		config:             config,
		frontierHistory:    make([][]*metrics.MetricReport, 0, config.WindowSize),
		improvementHistory: make([]float64, 0, config.WindowSize),
		stateHashes:        make([]string, 0, config.OscillationWindow),
		evaluator:          metrics.NewEvaluator(),
	}
}

// RecordIteration records metrics from an iteration for convergence tracking.
func (cd *ConvergenceDetector) RecordIteration(currentMetrics *metrics.MetricReport, candidates []*metrics.MetricReport, utility float64) {
	cd.mu.Lock()
	defer cd.mu.Unlock()

	// Track improvement
	improvement := 0.0
	if cd.lastUtility > 0 {
		improvement = utility - cd.lastUtility
	}
	cd.lastUtility = utility

	cd.improvementHistory = append(cd.improvementHistory, improvement)
	if len(cd.improvementHistory) > cd.config.WindowSize {
		cd.improvementHistory = cd.improvementHistory[1:]
	}

	// Track iterations without meaningful improvement
	if improvement >= cd.config.MinImprovement {
		cd.iterationsSinceImprovement = 0
	} else {
		cd.iterationsSinceImprovement++
	}

	// Track Pareto frontier if enabled
	if cd.config.EnableFrontierTracking && len(candidates) > 0 {
		frontier := cd.evaluator.ParetoFrontier(candidates)
		cd.frontierHistory = append(cd.frontierHistory, frontier)
		if len(cd.frontierHistory) > cd.config.WindowSize {
			cd.frontierHistory = cd.frontierHistory[1:]
		}
	}

	// Track state hash for oscillation detection
	if cd.config.EnableOscillationDetection && currentMetrics != nil {
		hash := cd.computeStateHash(currentMetrics)
		cd.stateHashes = append(cd.stateHashes, hash)
		if len(cd.stateHashes) > cd.config.OscillationWindow {
			cd.stateHashes = cd.stateHashes[1:]
		}
	}
}

// Check evaluates convergence status.
func (cd *ConvergenceDetector) Check() ConvergenceStatus {
	cd.mu.RLock()
	defer cd.mu.RUnlock()

	status := ConvergenceStatus{
		IterationsSinceImprovement: cd.iterationsSinceImprovement,
		AverageImprovement:         cd.averageImprovement(),
	}

	// Check for no improvement
	if cd.iterationsSinceImprovement >= cd.config.MaxIterationsWithoutImprovement {
		status.Converged = true
		status.Reason = "no_improvement"
		status.ConvergenceScore = 1.0
		return status
	}

	// Check frontier stability
	frontierStable := cd.frontierStableIterations()
	status.FrontierStableFor = frontierStable
	if cd.config.EnableFrontierTracking && frontierStable >= cd.config.StabilityThreshold {
		status.Converged = true
		status.Reason = "frontier_stable"
		status.ConvergenceScore = 1.0
		return status
	}

	// Check for oscillation
	if cd.config.EnableOscillationDetection {
		status.OscillationDetected = cd.detectOscillation()
		if status.OscillationDetected {
			status.Converged = true
			status.Reason = "oscillation_detected"
			status.ConvergenceScore = 1.0
			return status
		}
	}

	// Compute convergence score (how close to converging)
	status.ConvergenceScore = cd.computeConvergenceScore(frontierStable)

	return status
}

// Reset clears all tracking state.
func (cd *ConvergenceDetector) Reset() {
	cd.mu.Lock()
	defer cd.mu.Unlock()

	cd.frontierHistory = make([][]*metrics.MetricReport, 0, cd.config.WindowSize)
	cd.improvementHistory = make([]float64, 0, cd.config.WindowSize)
	cd.stateHashes = make([]string, 0, cd.config.OscillationWindow)
	cd.iterationsSinceImprovement = 0
	cd.lastUtility = 0
}

// averageImprovement computes the average improvement over the window.
func (cd *ConvergenceDetector) averageImprovement() float64 {
	if len(cd.improvementHistory) == 0 {
		return 0.0
	}

	sum := 0.0
	for _, imp := range cd.improvementHistory {
		sum += imp
	}
	return sum / float64(len(cd.improvementHistory))
}

// frontierStableIterations counts how many iterations the frontier has been stable.
func (cd *ConvergenceDetector) frontierStableIterations() int {
	if len(cd.frontierHistory) < 2 {
		return 0
	}

	stableCount := 0
	latest := cd.frontierHistory[len(cd.frontierHistory)-1]

	// Compare backwards from latest
	for i := len(cd.frontierHistory) - 2; i >= 0; i-- {
		if cd.frontiersEqual(latest, cd.frontierHistory[i]) {
			stableCount++
		} else {
			break
		}
	}

	return stableCount
}

// frontiersEqual checks if two Pareto frontiers are equivalent.
func (cd *ConvergenceDetector) frontiersEqual(a, b []*metrics.MetricReport) bool {
	if len(a) != len(b) {
		return false
	}

	// Create hash sets of frontier members
	hashesA := make(map[string]bool)
	for _, r := range a {
		hashesA[cd.computeStateHash(r)] = true
	}

	for _, r := range b {
		hash := cd.computeStateHash(r)
		if !hashesA[hash] {
			return false
		}
	}

	return true
}

// detectOscillation checks for cycling in state space.
func (cd *ConvergenceDetector) detectOscillation() bool {
	if len(cd.stateHashes) < 4 {
		return false
	}

	// Look for repeated hashes (cycles)
	seen := make(map[string]int)
	for _, hash := range cd.stateHashes {
		seen[hash]++
		if seen[hash] >= 2 {
			// Same state visited twice = potential cycle
			return true
		}
	}

	return false
}

// computeStateHash creates a hash of metric report for comparison.
func (cd *ConvergenceDetector) computeStateHash(m *metrics.MetricReport) string {
	if m == nil {
		return ""
	}

	// Create deterministic representation
	data := struct {
		Success    bool    `json:"s"`
		Duration   int64   `json:"d"`
		Complexity int     `json:"c"`
		Steps      int     `json:"p"`
		Reuse      float64 `json:"r"`
	}{
		Success:    m.ProofSuccess,
		Duration:   m.DurationMs / 100, // Bucket to reduce noise
		Complexity: m.Complexity,
		Steps:      m.ProofSteps,
		Reuse:      float64(int(m.ReuseRatio*100)) / 100, // Round to 2 decimals
	}

	jsonBytes, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:8]) // Use first 8 bytes
}

// computeConvergenceScore calculates how close to convergence (0.0-1.0).
func (cd *ConvergenceDetector) computeConvergenceScore(frontierStable int) float64 {
	score := 0.0

	// Factor 1: Iterations without improvement (40% weight)
	if cd.config.MaxIterationsWithoutImprovement > 0 {
		noImprovementRatio := float64(cd.iterationsSinceImprovement) / float64(cd.config.MaxIterationsWithoutImprovement)
		if noImprovementRatio > 1.0 {
			noImprovementRatio = 1.0
		}
		score += 0.4 * noImprovementRatio
	}

	// Factor 2: Frontier stability (40% weight)
	if cd.config.EnableFrontierTracking && cd.config.StabilityThreshold > 0 {
		stabilityRatio := float64(frontierStable) / float64(cd.config.StabilityThreshold)
		if stabilityRatio > 1.0 {
			stabilityRatio = 1.0
		}
		score += 0.4 * stabilityRatio
	}

	// Factor 3: Diminishing returns (20% weight)
	avgImprovement := cd.averageImprovement()
	if avgImprovement < cd.config.MinImprovement {
		// Near or below minimum = high convergence signal
		if avgImprovement <= 0 {
			score += 0.2
		} else {
			diminishingRatio := 1.0 - (avgImprovement / cd.config.MinImprovement)
			if diminishingRatio < 0 {
				diminishingRatio = 0
			}
			score += 0.2 * diminishingRatio
		}
	}

	return score
}

// GetConfig returns the current configuration.
func (cd *ConvergenceDetector) GetConfig() ConvergenceConfig {
	cd.mu.RLock()
	defer cd.mu.RUnlock()
	return cd.config
}

// SetConfig updates the configuration.
func (cd *ConvergenceDetector) SetConfig(config ConvergenceConfig) {
	cd.mu.Lock()
	defer cd.mu.Unlock()
	cd.config = config
}
