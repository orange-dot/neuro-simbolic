package metrics

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
	"time"
)

func TestNewAggregator(t *testing.T) {
	agg := NewAggregator()
	if agg == nil {
		t.Fatal("NewAggregator returned nil")
	}

	snapshot := agg.Snapshot()
	if snapshot.CacheMetrics.Hits != 0 {
		t.Errorf("expected 0 cache hits, got %d", snapshot.CacheMetrics.Hits)
	}
	if snapshot.ProofMetrics.TotalValidations != 0 {
		t.Errorf("expected 0 validations, got %d", snapshot.ProofMetrics.TotalValidations)
	}
}

func TestRecordValidation(t *testing.T) {
	tests := []struct {
		name            string
		validations     []struct {
			success         bool
			duration        time.Duration
			cacheHit        bool
			similarityScore float64
		}
		wantTotal      int64
		wantSuccessful int64
		wantFailed     int64
		wantSuccessRate float64
		wantCacheHits  int64
		wantCacheMisses int64
	}{
		{
			name: "single successful validation",
			validations: []struct {
				success         bool
				duration        time.Duration
				cacheHit        bool
				similarityScore float64
			}{
				{success: true, duration: 100 * time.Millisecond, cacheHit: false, similarityScore: 0},
			},
			wantTotal:      1,
			wantSuccessful: 1,
			wantFailed:     0,
			wantSuccessRate: 1.0,
			wantCacheHits:  0,
			wantCacheMisses: 1,
		},
		{
			name: "single failed validation",
			validations: []struct {
				success         bool
				duration        time.Duration
				cacheHit        bool
				similarityScore float64
			}{
				{success: false, duration: 200 * time.Millisecond, cacheHit: true, similarityScore: 0},
			},
			wantTotal:      1,
			wantSuccessful: 0,
			wantFailed:     1,
			wantSuccessRate: 0.0,
			wantCacheHits:  1,
			wantCacheMisses: 0,
		},
		{
			name: "mixed validations",
			validations: []struct {
				success         bool
				duration        time.Duration
				cacheHit        bool
				similarityScore float64
			}{
				{success: true, duration: 100 * time.Millisecond, cacheHit: true, similarityScore: 0.8},
				{success: true, duration: 150 * time.Millisecond, cacheHit: false, similarityScore: 0.9},
				{success: false, duration: 200 * time.Millisecond, cacheHit: true, similarityScore: 0.7},
				{success: true, duration: 50 * time.Millisecond, cacheHit: true, similarityScore: 0},
			},
			wantTotal:      4,
			wantSuccessful: 3,
			wantFailed:     1,
			wantSuccessRate: 0.75,
			wantCacheHits:  3,
			wantCacheMisses: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := NewAggregator()

			for _, v := range tt.validations {
				agg.RecordValidation(v.success, v.duration, v.cacheHit, v.similarityScore)
			}

			snapshot := agg.Snapshot()

			if snapshot.ProofMetrics.TotalValidations != tt.wantTotal {
				t.Errorf("TotalValidations = %d, want %d", snapshot.ProofMetrics.TotalValidations, tt.wantTotal)
			}
			if snapshot.ProofMetrics.Successful != tt.wantSuccessful {
				t.Errorf("Successful = %d, want %d", snapshot.ProofMetrics.Successful, tt.wantSuccessful)
			}
			if snapshot.ProofMetrics.Failed != tt.wantFailed {
				t.Errorf("Failed = %d, want %d", snapshot.ProofMetrics.Failed, tt.wantFailed)
			}
			if snapshot.ProofMetrics.SuccessRate != tt.wantSuccessRate {
				t.Errorf("SuccessRate = %f, want %f", snapshot.ProofMetrics.SuccessRate, tt.wantSuccessRate)
			}
			if snapshot.CacheMetrics.Hits != tt.wantCacheHits {
				t.Errorf("CacheHits = %d, want %d", snapshot.CacheMetrics.Hits, tt.wantCacheHits)
			}
			if snapshot.CacheMetrics.Misses != tt.wantCacheMisses {
				t.Errorf("CacheMisses = %d, want %d", snapshot.CacheMetrics.Misses, tt.wantCacheMisses)
			}
		})
	}
}

func TestAverageDuration(t *testing.T) {
	agg := NewAggregator()

	agg.RecordValidation(true, 100*time.Millisecond, false, 0)
	agg.RecordValidation(true, 200*time.Millisecond, false, 0)
	agg.RecordValidation(false, 300*time.Millisecond, false, 0)

	snapshot := agg.Snapshot()

	// Expected average: (100 + 200 + 300) / 3 = 200 ms
	expectedAvg := 200.0
	if snapshot.ProofMetrics.AverageDuration != expectedAvg {
		t.Errorf("AverageDuration = %f, want %f", snapshot.ProofMetrics.AverageDuration, expectedAvg)
	}
}

func TestSetCacheStats(t *testing.T) {
	agg := NewAggregator()

	agg.SetCacheStats(100, 50, 10, 5000)

	snapshot := agg.Snapshot()

	if snapshot.CacheMetrics.Hits != 100 {
		t.Errorf("Hits = %d, want 100", snapshot.CacheMetrics.Hits)
	}
	if snapshot.CacheMetrics.Misses != 50 {
		t.Errorf("Misses = %d, want 50", snapshot.CacheMetrics.Misses)
	}
	if snapshot.CacheMetrics.Evictions != 10 {
		t.Errorf("Evictions = %d, want 10", snapshot.CacheMetrics.Evictions)
	}
	if snapshot.CacheMetrics.TotalSaved != 5000 {
		t.Errorf("TotalSaved = %d, want 5000", snapshot.CacheMetrics.TotalSaved)
	}

	// Check hit rate calculation: 100 / (100 + 50) = 0.666...
	expectedHitRate := float64(100) / float64(150)
	if snapshot.CacheMetrics.HitRate != expectedHitRate {
		t.Errorf("HitRate = %f, want %f", snapshot.CacheMetrics.HitRate, expectedHitRate)
	}
}

func TestSimilarityMetrics(t *testing.T) {
	agg := NewAggregator()
	agg.SetSimilarityThreshold(0.75)

	// Record validations with varying similarity scores
	agg.RecordValidation(true, 100*time.Millisecond, false, 0.8)  // above threshold, used
	agg.RecordValidation(true, 100*time.Millisecond, false, 0.9)  // above threshold, used
	agg.RecordValidation(true, 100*time.Millisecond, false, 0.5)  // below threshold, not used
	agg.RecordValidation(true, 100*time.Millisecond, false, 0.0)  // no hint

	snapshot := agg.Snapshot()

	if snapshot.SimilarityMetrics.HintsProvided != 3 {
		t.Errorf("HintsProvided = %d, want 3", snapshot.SimilarityMetrics.HintsProvided)
	}
	if snapshot.SimilarityMetrics.HintsUsed != 2 {
		t.Errorf("HintsUsed = %d, want 2", snapshot.SimilarityMetrics.HintsUsed)
	}
	if snapshot.SimilarityMetrics.Threshold != 0.75 {
		t.Errorf("Threshold = %f, want 0.75", snapshot.SimilarityMetrics.Threshold)
	}

	// Average score: (0.8 + 0.9 + 0.5) / 3 = 0.733...
	expectedAvg := (0.8 + 0.9 + 0.5) / 3.0
	tolerance := 0.0001
	diff := snapshot.SimilarityMetrics.AverageScore - expectedAvg
	if diff < -tolerance || diff > tolerance {
		t.Errorf("AverageScore = %f, want %f", snapshot.SimilarityMetrics.AverageScore, expectedAvg)
	}
}

func TestExportJSON(t *testing.T) {
	agg := NewAggregator()
	agg.SetSimilarityThreshold(0.8)

	agg.RecordValidation(true, 100*time.Millisecond, true, 0.9)
	agg.RecordValidation(false, 200*time.Millisecond, false, 0.7)

	var buf bytes.Buffer
	err := agg.ExportJSON(&buf)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	// Verify it's valid JSON
	var metrics DashboardMetrics
	err = json.Unmarshal(buf.Bytes(), &metrics)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	// Verify some fields
	if metrics.ProofMetrics.TotalValidations != 2 {
		t.Errorf("TotalValidations = %d, want 2", metrics.ProofMetrics.TotalValidations)
	}
	if metrics.ProofMetrics.Successful != 1 {
		t.Errorf("Successful = %d, want 1", metrics.ProofMetrics.Successful)
	}
	if metrics.ProofMetrics.SuccessRate != 0.5 {
		t.Errorf("SuccessRate = %f, want 0.5", metrics.ProofMetrics.SuccessRate)
	}
	if metrics.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}

func TestReset(t *testing.T) {
	agg := NewAggregator()
	agg.SetSimilarityThreshold(0.8)

	agg.RecordValidation(true, 100*time.Millisecond, true, 0.9)
	agg.SetCacheStats(100, 50, 10, 5000)

	// Verify data is recorded
	snapshot := agg.Snapshot()
	if snapshot.ProofMetrics.TotalValidations != 1 {
		t.Errorf("Before reset: TotalValidations = %d, want 1", snapshot.ProofMetrics.TotalValidations)
	}

	// Reset
	agg.Reset()

	// Verify data is cleared
	snapshot = agg.Snapshot()
	if snapshot.ProofMetrics.TotalValidations != 0 {
		t.Errorf("After reset: TotalValidations = %d, want 0", snapshot.ProofMetrics.TotalValidations)
	}
	if snapshot.CacheMetrics.Hits != 0 {
		t.Errorf("After reset: CacheHits = %d, want 0", snapshot.CacheMetrics.Hits)
	}

	// Threshold should be preserved
	if snapshot.SimilarityMetrics.Threshold != 0.8 {
		t.Errorf("After reset: Threshold = %f, want 0.8", snapshot.SimilarityMetrics.Threshold)
	}
}

func TestConcurrentAccess(t *testing.T) {
	agg := NewAggregator()
	const numGoroutines = 100
	const recordsPerGoroutine = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < recordsPerGoroutine; j++ {
				agg.RecordValidation(j%2 == 0, time.Duration(j)*time.Millisecond, j%3 == 0, float64(j)/100.0)
			}
		}()
	}

	// Also test concurrent reads
	readDone := make(chan struct{})
	go func() {
		for {
			select {
			case <-readDone:
				return
			default:
				_ = agg.Snapshot()
			}
		}
	}()

	wg.Wait()
	close(readDone)

	snapshot := agg.Snapshot()
	expectedTotal := int64(numGoroutines * recordsPerGoroutine)
	if snapshot.ProofMetrics.TotalValidations != expectedTotal {
		t.Errorf("TotalValidations = %d, want %d", snapshot.ProofMetrics.TotalValidations, expectedTotal)
	}
}

func TestHitRateZeroDivision(t *testing.T) {
	agg := NewAggregator()
	snapshot := agg.Snapshot()

	// With no cache operations, hit rate should be 0 (not NaN or panic)
	if snapshot.CacheMetrics.HitRate != 0.0 {
		t.Errorf("HitRate = %f, want 0.0", snapshot.CacheMetrics.HitRate)
	}
}

func TestSuccessRateZeroDivision(t *testing.T) {
	agg := NewAggregator()
	snapshot := agg.Snapshot()

	// With no validations, success rate should be 0 (not NaN or panic)
	if snapshot.ProofMetrics.SuccessRate != 0.0 {
		t.Errorf("SuccessRate = %f, want 0.0", snapshot.ProofMetrics.SuccessRate)
	}
}

func TestAverageScoreZeroDivision(t *testing.T) {
	agg := NewAggregator()
	snapshot := agg.Snapshot()

	// With no hints provided, average score should be 0 (not NaN or panic)
	if snapshot.SimilarityMetrics.AverageScore != 0.0 {
		t.Errorf("AverageScore = %f, want 0.0", snapshot.SimilarityMetrics.AverageScore)
	}
}

func TestAverageDurationZeroDivision(t *testing.T) {
	agg := NewAggregator()
	snapshot := agg.Snapshot()

	// With no validations, average duration should be 0 (not NaN or panic)
	if snapshot.ProofMetrics.AverageDuration != 0.0 {
		t.Errorf("AverageDuration = %f, want 0.0", snapshot.ProofMetrics.AverageDuration)
	}
}

func TestSnapshotIsImmutable(t *testing.T) {
	agg := NewAggregator()
	agg.RecordValidation(true, 100*time.Millisecond, true, 0.9)

	snapshot1 := agg.Snapshot()
	total1 := snapshot1.ProofMetrics.TotalValidations

	// Record more validations
	agg.RecordValidation(true, 100*time.Millisecond, true, 0.9)

	// Original snapshot should be unchanged
	if snapshot1.ProofMetrics.TotalValidations != total1 {
		t.Errorf("Snapshot was mutated: got %d, want %d", snapshot1.ProofMetrics.TotalValidations, total1)
	}

	// New snapshot should reflect new data
	snapshot2 := agg.Snapshot()
	if snapshot2.ProofMetrics.TotalValidations != 2 {
		t.Errorf("New snapshot should have 2 validations, got %d", snapshot2.ProofMetrics.TotalValidations)
	}
}
