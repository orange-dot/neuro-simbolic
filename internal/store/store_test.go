package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	storeDir := filepath.Join(tmpDir, "artifacts")
	s, err := New(storeDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	if s == nil {
		t.Fatal("expected store to be non-nil")
	}
	if s.Dir != storeDir {
		t.Errorf("expected dir '%s', got '%s'", storeDir, s.Dir)
	}

	// Verify directory was created
	info, err := os.Stat(storeDir)
	if err != nil {
		t.Fatalf("store directory should exist: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory")
	}
}

func TestNew_ExistingDir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create store on existing directory should work
	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store on existing dir: %v", err)
	}
	if s == nil {
		t.Fatal("expected store to be non-nil")
	}
}

func TestStore_Save(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "test_candidate",
		ProofName:     "test_proof",
		Success:       true,
		Timestamp:     time.Now(),
		Duration:      100 * time.Millisecond,
	}

	id, err := s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}
	if id == "" {
		t.Error("expected non-empty ID")
	}
	if len(id) != 16 { // 8 bytes = 16 hex chars
		t.Errorf("expected ID length 16, got %d", len(id))
	}

	// Verify file exists
	path := filepath.Join(tmpDir, id+".json")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("artifact file should exist: %v", err)
	}
}

func TestStore_SaveWithMetrics(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "test_candidate",
		ProofName:     "test_proof",
		Success:       true,
		Timestamp:     time.Now(),
		Duration:      100 * time.Millisecond,
		Metrics: &MetricData{
			DurationMs:   100,
			ProofSteps:   5,
			Complexity:   3,
			ReuseRatio:   0.7,
			ErrorCount:   0,
			WarningCount: 1,
			Additional:   map[string]float64{"custom_metric": 42.0},
		},
		IRHash: "abc123hash",
	}

	id, err := s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact with metrics: %v", err)
	}

	// Load and verify
	loaded, err := s.Load(id)
	if err != nil {
		t.Fatalf("failed to load artifact: %v", err)
	}
	if loaded.Metrics == nil {
		t.Fatal("expected metrics to be loaded")
	}
	if loaded.Metrics.DurationMs != 100 {
		t.Errorf("expected DurationMs 100, got %d", loaded.Metrics.DurationMs)
	}
	if loaded.Metrics.ReuseRatio != 0.7 {
		t.Errorf("expected ReuseRatio 0.7, got %f", loaded.Metrics.ReuseRatio)
	}
	if loaded.IRHash != "abc123hash" {
		t.Errorf("expected IRHash 'abc123hash', got '%s'", loaded.IRHash)
	}
}

func TestStore_Load(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	timestamp := time.Now().Truncate(time.Second)
	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "test_candidate",
		ProofName:     "test_proof",
		Success:       true,
		Timestamp:     timestamp,
		Duration:      100 * time.Millisecond,
		ErrorMessage:  "test error",
	}

	id, err := s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	loaded, err := s.Load(id)
	if err != nil {
		t.Fatalf("failed to load artifact: %v", err)
	}

	if loaded.SpecName != "test_spec" {
		t.Errorf("expected SpecName 'test_spec', got '%s'", loaded.SpecName)
	}
	if loaded.CandidateName != "test_candidate" {
		t.Errorf("expected CandidateName 'test_candidate', got '%s'", loaded.CandidateName)
	}
	if loaded.ProofName != "test_proof" {
		t.Errorf("expected ProofName 'test_proof', got '%s'", loaded.ProofName)
	}
	if !loaded.Success {
		t.Error("expected Success to be true")
	}
	if loaded.ErrorMessage != "test error" {
		t.Errorf("expected ErrorMessage 'test error', got '%s'", loaded.ErrorMessage)
	}
}

func TestStore_Load_NotFound(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	_, err = s.Load("nonexistent_id")
	if err == nil {
		t.Error("expected error for non-existent artifact")
	}
}

func TestStore_Delete(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "test_candidate",
		ProofName:     "test_proof",
		Success:       true,
		Timestamp:     time.Now(),
	}

	id, err := s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	// Delete
	err = s.Delete(id)
	if err != nil {
		t.Fatalf("failed to delete artifact: %v", err)
	}

	// Verify it's gone
	_, err = s.Load(id)
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestStore_Delete_NotFound(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	err = s.Delete("nonexistent_id")
	if err == nil {
		t.Error("expected error for deleting non-existent artifact")
	}
}

func TestStore_List(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Empty store
	ids, err := s.List()
	if err != nil {
		t.Fatalf("failed to list artifacts: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("expected 0 artifacts in empty store, got %d", len(ids))
	}

	// Add artifacts
	var savedIDs []string
	for i := 0; i < 3; i++ {
		artifact := Artifact{
			SpecName:      "spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
		}
		id, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact %d: %v", i, err)
		}
		savedIDs = append(savedIDs, id)
	}

	// List again
	ids, err = s.List()
	if err != nil {
		t.Fatalf("failed to list artifacts: %v", err)
	}
	if len(ids) != 3 {
		t.Errorf("expected 3 artifacts, got %d", len(ids))
	}

	// Verify all saved IDs are in the list
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}
	for _, savedID := range savedIDs {
		if !idMap[savedID] {
			t.Errorf("saved ID '%s' not found in list", savedID)
		}
	}
}

func TestStore_FindBySpec(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts for different specs
	specs := []string{"spec_a", "spec_b", "spec_a", "spec_c", "spec_a"}
	for i, spec := range specs {
		artifact := Artifact{
			SpecName:      spec,
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	// Find spec_a
	artifacts, err := s.FindBySpec("spec_a")
	if err != nil {
		t.Fatalf("failed to find by spec: %v", err)
	}
	if len(artifacts) != 3 {
		t.Errorf("expected 3 artifacts for spec_a, got %d", len(artifacts))
	}

	// Find spec_b
	artifacts, err = s.FindBySpec("spec_b")
	if err != nil {
		t.Fatalf("failed to find by spec: %v", err)
	}
	if len(artifacts) != 1 {
		t.Errorf("expected 1 artifact for spec_b, got %d", len(artifacts))
	}

	// Find non-existent spec
	artifacts, err = s.FindBySpec("spec_nonexistent")
	if err != nil {
		t.Fatalf("failed to find by spec: %v", err)
	}
	if len(artifacts) != 0 {
		t.Errorf("expected 0 artifacts for non-existent spec, got %d", len(artifacts))
	}
}

func TestStore_FindByIRHash(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts with different IR hashes
	hashes := []string{"hash_a", "hash_b", "hash_a", "hash_c"}
	for i, hash := range hashes {
		artifact := Artifact{
			SpecName:      "spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
			IRHash:        hash,
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	// Find hash_a
	artifacts, err := s.FindByIRHash("hash_a")
	if err != nil {
		t.Fatalf("failed to find by IR hash: %v", err)
	}
	if len(artifacts) != 2 {
		t.Errorf("expected 2 artifacts for hash_a, got %d", len(artifacts))
	}

	// Find non-existent hash
	artifacts, err = s.FindByIRHash("hash_nonexistent")
	if err != nil {
		t.Fatalf("failed to find by IR hash: %v", err)
	}
	if len(artifacts) != 0 {
		t.Errorf("expected 0 artifacts for non-existent hash, got %d", len(artifacts))
	}
}

func TestStore_GetLatestSuccessful(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	baseTime := time.Now()

	// Add artifacts with varying timestamps and success
	artifacts := []struct {
		timestamp time.Time
		success   bool
	}{
		{baseTime, true},
		{baseTime.Add(1 * time.Hour), false},
		{baseTime.Add(2 * time.Hour), true},
		{baseTime.Add(3 * time.Hour), false},
	}

	for i, a := range artifacts {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       a.success,
			Timestamp:     a.timestamp,
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact %d: %v", i, err)
		}
	}

	// Get latest successful
	latest, err := s.GetLatestSuccessful("test_spec")
	if err != nil {
		t.Fatalf("failed to get latest successful: %v", err)
	}
	if latest == nil {
		t.Fatal("expected non-nil latest successful")
	}
	if !latest.Success {
		t.Error("expected latest to be successful")
	}
	// Should be the one at baseTime + 2 hours
	expectedTime := baseTime.Add(2 * time.Hour)
	if !latest.Timestamp.Equal(expectedTime) {
		t.Errorf("expected timestamp %v, got %v", expectedTime, latest.Timestamp)
	}
}

func TestStore_GetLatestSuccessful_NoSuccessful(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add only failed artifacts
	for i := 0; i < 3; i++ {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       false,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	latest, err := s.GetLatestSuccessful("test_spec")
	if err != nil {
		t.Fatalf("failed to get latest successful: %v", err)
	}
	if latest != nil {
		t.Error("expected nil when no successful artifacts exist")
	}
}

func TestStore_GetLatestSuccessful_NonExistentSpec(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	latest, err := s.GetLatestSuccessful("nonexistent_spec")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if latest != nil {
		t.Error("expected nil for non-existent spec")
	}
}

func TestStore_GetBestByMetric_LowerIsBetter(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts with varying durations
	durations := []int64{100, 50, 200, 75}
	for i, dur := range durations {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
			Metrics: &MetricData{
				DurationMs: dur,
			},
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	// Get best by duration_ms (lower is better)
	best, err := s.GetBestByMetric("test_spec", "duration_ms")
	if err != nil {
		t.Fatalf("failed to get best by metric: %v", err)
	}
	if best == nil {
		t.Fatal("expected non-nil best")
	}
	if best.Metrics.DurationMs != 50 {
		t.Errorf("expected best duration 50, got %d", best.Metrics.DurationMs)
	}
}

func TestStore_GetBestByMetric_HigherIsBetter(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts with varying reuse ratios
	ratios := []float64{0.5, 0.8, 0.3, 0.9}
	for i, ratio := range ratios {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
			Metrics: &MetricData{
				ReuseRatio: ratio,
			},
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	// Get best by reuse_ratio (higher is better)
	best, err := s.GetBestByMetric("test_spec", "reuse_ratio")
	if err != nil {
		t.Fatalf("failed to get best by metric: %v", err)
	}
	if best == nil {
		t.Fatal("expected non-nil best")
	}
	if best.Metrics.ReuseRatio != 0.9 {
		t.Errorf("expected best reuse_ratio 0.9, got %f", best.Metrics.ReuseRatio)
	}
}

func TestStore_GetBestByMetric_CustomMetric(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts with custom metrics
	values := []float64{10, 30, 20}
	for i, val := range values {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
			Metrics: &MetricData{
				Additional: map[string]float64{"custom_score": val},
			},
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	// Get best by custom metric (higher is better since not in lowerIsBetter list)
	best, err := s.GetBestByMetric("test_spec", "custom_score")
	if err != nil {
		t.Fatalf("failed to get best by metric: %v", err)
	}
	if best == nil {
		t.Fatal("expected non-nil best")
	}
	if best.Metrics.Additional["custom_score"] != 30 {
		t.Errorf("expected best custom_score 30, got %f", best.Metrics.Additional["custom_score"])
	}
}

func TestStore_GetBestByMetric_NoMetrics(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts without metrics
	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "candidate",
		ProofName:     "proof",
		Success:       true,
		Timestamp:     time.Now(),
	}
	_, err = s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	best, err := s.GetBestByMetric("test_spec", "duration_ms")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if best != nil {
		t.Error("expected nil when no artifacts have metrics")
	}
}

func TestStore_GetMetricHistory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	baseTime := time.Now()
	durations := []int64{100, 80, 120, 70}
	successes := []bool{true, true, false, true}

	for i, dur := range durations {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       successes[i],
			Timestamp:     baseTime.Add(time.Duration(i) * time.Hour),
			Metrics: &MetricData{
				DurationMs: dur,
			},
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	points, err := s.GetMetricHistory("test_spec", "duration_ms")
	if err != nil {
		t.Fatalf("failed to get metric history: %v", err)
	}
	if len(points) != 4 {
		t.Errorf("expected 4 points, got %d", len(points))
	}

	// Verify point data
	foundValues := make(map[float64]bool)
	for _, p := range points {
		foundValues[p.Value] = true
	}
	for _, dur := range durations {
		if !foundValues[float64(dur)] {
			t.Errorf("expected to find duration %d in history", dur)
		}
	}
}

func TestStore_GetMetricHistory_CustomMetric(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts with custom metrics
	for i := 0; i < 3; i++ {
		artifact := Artifact{
			SpecName:      "test_spec",
			CandidateName: "candidate",
			ProofName:     "proof",
			Success:       true,
			Timestamp:     time.Now().Add(time.Duration(i) * time.Second),
			Metrics: &MetricData{
				Additional: map[string]float64{"custom": float64(i * 10)},
			},
		}
		_, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact: %v", err)
		}
	}

	points, err := s.GetMetricHistory("test_spec", "custom")
	if err != nil {
		t.Fatalf("failed to get metric history: %v", err)
	}
	if len(points) != 3 {
		t.Errorf("expected 3 points, got %d", len(points))
	}
}

func TestStore_GetMetricHistory_NoMetrics(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Add artifacts without metrics
	artifact := Artifact{
		SpecName:      "test_spec",
		CandidateName: "candidate",
		ProofName:     "proof",
		Success:       true,
		Timestamp:     time.Now(),
	}
	_, err = s.Save(artifact)
	if err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	points, err := s.GetMetricHistory("test_spec", "duration_ms")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(points) != 0 {
		t.Errorf("expected 0 points when no artifacts have metrics, got %d", len(points))
	}
}

func TestStore_UniqueIDs(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "store_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	s, err := New(tmpDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Save multiple artifacts with different timestamps and unique names
	ids := make(map[string]bool)
	baseTime := time.Now()
	for i := 0; i < 10; i++ {
		artifact := Artifact{
			SpecName:      "spec_" + string(rune('a'+i)),
			CandidateName: "candidate_" + string(rune('a'+i)),
			ProofName:     "proof_" + string(rune('a'+i)),
			Success:       true,
			Timestamp:     baseTime.Add(time.Duration(i) * time.Second),
		}
		id, err := s.Save(artifact)
		if err != nil {
			t.Fatalf("failed to save artifact %d: %v", i, err)
		}
		if ids[id] {
			t.Errorf("duplicate ID generated: %s", id)
		}
		ids[id] = true
	}
}
