package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

func TestSimilarityCache_ExactMatch(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "similarity_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cachePath := filepath.Join(tmpDir, "cache.json")

	sc, err := NewSimilarityCache(SimilarityCacheConfig{
		Capacity:  10,
		CachePath: cachePath,
		Graph:     nil, // No graph for exact match test
		Threshold: 0.85,
	})
	if err != nil {
		t.Fatalf("failed to create similarity cache: %v", err)
	}

	ir := []byte(`{"spec":{"name":"test","state":"Nat"}}`)
	key := ComputeKey(ir)

	// Add entry
	sc.Put(&Entry{Key: key, Success: true, Duration: 100})

	// Exact match should return entry, no hint
	entry, hint := sc.GetWithSimilarity(ir)
	if entry == nil {
		t.Error("expected exact match to return entry")
	}
	if hint != nil {
		t.Error("expected no hint for exact match")
	}
	if !entry.Success {
		t.Error("expected success to be true")
	}
}

func TestSimilarityCache_NoMatch(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "similarity_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cachePath := filepath.Join(tmpDir, "cache.json")

	sc, err := NewSimilarityCache(SimilarityCacheConfig{
		Capacity:  10,
		CachePath: cachePath,
		Graph:     nil, // No graph
		Threshold: 0.85,
	})
	if err != nil {
		t.Fatalf("failed to create similarity cache: %v", err)
	}

	ir := []byte(`{"spec":{"name":"test","state":"Nat"}}`)

	// No match should return nil, nil
	entry, hint := sc.GetWithSimilarity(ir)
	if entry != nil {
		t.Error("expected no entry for cache miss")
	}
	if hint != nil {
		t.Error("expected no hint without graph")
	}
}

func TestSimilarityCache_WithGraph(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "similarity_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cachePath := filepath.Join(tmpDir, "cache.json")

	// Create a knowledge graph with a similar spec and proof
	graph := knowledge.NewGraphStore()

	// Add a spec node with explicit ID to avoid timestamp collision
	specNode := knowledge.NewNode(knowledge.NodeSpec, "similar_spec")
	specNode.ID = "spec-unique-id-001"
	specContent := knowledge.SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
		Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
	}
	if err := specNode.SetContent(specContent); err != nil {
		t.Fatalf("failed to set spec content: %v", err)
	}
	if err := graph.AddNode(specNode); err != nil {
		t.Fatalf("failed to add spec node: %v", err)
	}

	// Add a proof node with explicit ID
	proofNode := knowledge.NewNode(knowledge.NodeProof, "proof_for_similar")
	proofNode.ID = "proof-unique-id-001"
	proofContent := knowledge.ProofContent{
		Tactics:    []string{"simp", "omega"},
		Success:    true,
		DurationMs: 50,
	}
	if err := proofNode.SetContent(proofContent); err != nil {
		t.Fatalf("failed to set proof content: %v", err)
	}
	if err := graph.AddNode(proofNode); err != nil {
		t.Fatalf("failed to add proof node: %v", err)
	}

	// Add edge: proof proves spec
	edge := knowledge.NewEdge(knowledge.EdgeProves, "proof-unique-id-001", "spec-unique-id-001")
	edge.Weight = 1.0
	if err := graph.AddEdge(edge); err != nil {
		t.Fatalf("failed to add edge: %v", err)
	}

	// Create cache with graph
	sc, err := NewSimilarityCache(SimilarityCacheConfig{
		Capacity:  10,
		CachePath: cachePath,
		Graph:     graph,
		Threshold: 0.3, // Lower threshold for test
	})
	if err != nil {
		t.Fatalf("failed to create similarity cache: %v", err)
	}

	// Query with similar IR (same state type)
	ir := []byte(`{"spec":{"name":"test","state":"Nat","inv":{"op":"le","args":[{"var":"x"},{"lit":100}]},"goal":{"op":"lt","args":[{"var":"x"},{"lit":101}]}}}`)

	entry, hint := sc.GetWithSimilarity(ir)
	if entry != nil {
		t.Error("expected no exact match")
	}
	if hint == nil {
		t.Error("expected similarity hint from graph")
		return
	}
	if !hint.Success {
		t.Error("expected hint to indicate successful proof")
	}
	if len(hint.ProofTactics) == 0 {
		t.Error("expected hint to contain tactics")
	}
	if hint.Similarity < 0.3 {
		t.Errorf("expected similarity >= 0.3, got %f", hint.Similarity)
	}
}

func TestSimilarityCache_Threshold(t *testing.T) {
	sc := &SimilarityCache{
		PersistentCache: &PersistentCache{Cache: New(10)},
		threshold:       0.85,
	}

	// Test default threshold
	if sc.Threshold() != 0.85 {
		t.Errorf("expected threshold 0.85, got %f", sc.Threshold())
	}

	// Test setting threshold
	sc.SetThreshold(0.9)
	if sc.Threshold() != 0.9 {
		t.Errorf("expected threshold 0.9, got %f", sc.Threshold())
	}

	// Test invalid threshold (should not change)
	sc.SetThreshold(0)
	if sc.Threshold() != 0.9 {
		t.Error("threshold should not change for invalid value 0")
	}

	sc.SetThreshold(1.5)
	if sc.Threshold() != 0.9 {
		t.Error("threshold should not change for value > 1.0")
	}
}

func TestSimilarityCache_HasGraph(t *testing.T) {
	sc := &SimilarityCache{
		PersistentCache: &PersistentCache{Cache: New(10)},
		threshold:       0.85,
	}

	if sc.HasGraph() {
		t.Error("expected HasGraph to be false")
	}

	graph := knowledge.NewGraphStore()
	sc.SetGraph(graph)

	if !sc.HasGraph() {
		t.Error("expected HasGraph to be true after SetGraph")
	}

	sc.SetGraph(nil)
	if sc.HasGraph() {
		t.Error("expected HasGraph to be false after SetGraph(nil)")
	}
}
