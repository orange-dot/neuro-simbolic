// Package metrics provides quantitative evaluation of proof improvements.
package metrics

import (
	"encoding/json"
	"io"
	"sync"
	"time"
)

// CacheMetrics tracks cache performance statistics.
type CacheMetrics struct {
	HitRate    float64 `json:"hit_rate"`
	Hits       int64   `json:"hits"`
	Misses     int64   `json:"misses"`
	Evictions  int64   `json:"evictions"`
	TotalSaved int64   `json:"total_saved_ms"` // ms saved from cache hits
}

// ProofMetrics tracks proof validation statistics.
type ProofMetrics struct {
	TotalValidations int64   `json:"total_validations"`
	Successful       int64   `json:"successful"`
	Failed           int64   `json:"failed"`
	SuccessRate      float64 `json:"success_rate"`
	AverageDuration  float64 `json:"average_duration_ms"` // ms
}

// SimilarityMetrics tracks hint usage statistics.
type SimilarityMetrics struct {
	HintsProvided int64   `json:"hints_provided"`
	HintsUsed     int64   `json:"hints_used"`
	AverageScore  float64 `json:"average_score"`
	Threshold     float64 `json:"threshold"`
}

// DashboardMetrics aggregates all metrics for the pipeline dashboard.
type DashboardMetrics struct {
	Timestamp         time.Time         `json:"timestamp"`
	CacheMetrics      CacheMetrics      `json:"cache_metrics"`
	ProofMetrics      ProofMetrics      `json:"proof_metrics"`
	SimilarityMetrics SimilarityMetrics `json:"similarity_metrics"`
}

// validationRecord holds data for a single validation event.
type validationRecord struct {
	success         bool
	duration        time.Duration
	cacheHit        bool
	similarityScore float64
	hintProvided    bool
}

// Aggregator collects and aggregates pipeline metrics.
type Aggregator struct {
	mu sync.RWMutex

	// Cache statistics (set externally)
	cacheHits      int64
	cacheMisses    int64
	cacheEvictions int64
	cacheTotalSaved int64

	// Proof validation statistics
	totalValidations int64
	successfulProofs int64
	failedProofs     int64
	totalDuration    int64 // accumulated duration in nanoseconds

	// Similarity/hint statistics
	hintsProvided       int64
	hintsUsed           int64
	totalSimilarityScore float64
	similarityThreshold float64
}

// NewAggregator creates a new metrics aggregator.
func NewAggregator() *Aggregator {
	return &Aggregator{
		similarityThreshold: 0.0,
	}
}

// RecordValidation records a single proof validation event.
func (a *Aggregator) RecordValidation(success bool, duration time.Duration, cacheHit bool, similarityScore float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.totalValidations++
	if success {
		a.successfulProofs++
	} else {
		a.failedProofs++
	}
	a.totalDuration += duration.Nanoseconds()

	// Track cache hit/miss for local statistics
	if cacheHit {
		a.cacheHits++
	} else {
		a.cacheMisses++
	}

	// Track similarity/hint usage
	if similarityScore > 0 {
		a.hintsProvided++
		a.totalSimilarityScore += similarityScore
		if similarityScore >= a.similarityThreshold {
			a.hintsUsed++
		}
	}
}

// SetCacheStats sets the cache statistics from external cache.Stats.
// This accepts the raw values from cache.Stats structure.
func (a *Aggregator) SetCacheStats(hits, misses, evictions, totalSaved int64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.cacheHits = hits
	a.cacheMisses = misses
	a.cacheEvictions = evictions
	a.cacheTotalSaved = totalSaved
}

// SetSimilarityThreshold sets the threshold for considering a hint "used".
func (a *Aggregator) SetSimilarityThreshold(threshold float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.similarityThreshold = threshold
}

// Snapshot returns the current aggregated metrics.
func (a *Aggregator) Snapshot() *DashboardMetrics {
	a.mu.RLock()
	defer a.mu.RUnlock()

	metrics := &DashboardMetrics{
		Timestamp: time.Now(),
	}

	// Compute cache metrics
	totalCacheOps := a.cacheHits + a.cacheMisses
	var hitRate float64
	if totalCacheOps > 0 {
		hitRate = float64(a.cacheHits) / float64(totalCacheOps)
	}
	metrics.CacheMetrics = CacheMetrics{
		HitRate:    hitRate,
		Hits:       a.cacheHits,
		Misses:     a.cacheMisses,
		Evictions:  a.cacheEvictions,
		TotalSaved: a.cacheTotalSaved,
	}

	// Compute proof metrics
	var successRate float64
	if a.totalValidations > 0 {
		successRate = float64(a.successfulProofs) / float64(a.totalValidations)
	}
	var avgDuration float64
	if a.totalValidations > 0 {
		// Convert nanoseconds to milliseconds
		avgDuration = float64(a.totalDuration) / float64(a.totalValidations) / 1e6
	}
	metrics.ProofMetrics = ProofMetrics{
		TotalValidations: a.totalValidations,
		Successful:       a.successfulProofs,
		Failed:           a.failedProofs,
		SuccessRate:      successRate,
		AverageDuration:  avgDuration,
	}

	// Compute similarity metrics
	var avgScore float64
	if a.hintsProvided > 0 {
		avgScore = a.totalSimilarityScore / float64(a.hintsProvided)
	}
	metrics.SimilarityMetrics = SimilarityMetrics{
		HintsProvided: a.hintsProvided,
		HintsUsed:     a.hintsUsed,
		AverageScore:  avgScore,
		Threshold:     a.similarityThreshold,
	}

	return metrics
}

// ExportJSON writes the current metrics as formatted JSON to the writer.
func (a *Aggregator) ExportJSON(w io.Writer) error {
	metrics := a.Snapshot()
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(metrics)
}

// Reset clears all aggregated metrics.
func (a *Aggregator) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.cacheHits = 0
	a.cacheMisses = 0
	a.cacheEvictions = 0
	a.cacheTotalSaved = 0
	a.totalValidations = 0
	a.successfulProofs = 0
	a.failedProofs = 0
	a.totalDuration = 0
	a.hintsProvided = 0
	a.hintsUsed = 0
	a.totalSimilarityScore = 0
	// Note: similarityThreshold is intentionally NOT reset
}
