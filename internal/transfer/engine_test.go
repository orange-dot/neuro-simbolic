package transfer

import (
	"encoding/json"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// Helper function to create a test graph with specs and proofs.
func setupTestGraph(t *testing.T) *knowledge.GraphStore {
	t.Helper()
	graph := knowledge.NewGraphStore()

	// Add spec node 1: simple nat spec
	spec1 := knowledge.NewNode(knowledge.NodeSpec, "nat_bound_spec")
	spec1.ID = "spec-001"
	spec1Content := knowledge.SpecContent{
		State:  "Nat",
		Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
		Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
		Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
		Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
	}
	if err := spec1.SetContent(spec1Content); err != nil {
		t.Fatalf("failed to set spec1 content: %v", err)
	}
	if err := graph.AddNode(spec1); err != nil {
		t.Fatalf("failed to add spec1: %v", err)
	}

	// Add proof for spec1
	proof1 := knowledge.NewNode(knowledge.NodeProof, "proof_nat_bound")
	proof1.ID = "proof-001"
	proof1Content := knowledge.ProofContent{
		Tactics:    []string{"simp", "omega", "done"},
		LeanCode:   "theorem nat_bound : x <= 100 -> x < 101 := by simp; omega; done",
		Success:    true,
		DurationMs: 50,
	}
	if err := proof1.SetContent(proof1Content); err != nil {
		t.Fatalf("failed to set proof1 content: %v", err)
	}
	if err := graph.AddNode(proof1); err != nil {
		t.Fatalf("failed to add proof1: %v", err)
	}

	// Add edge: proof1 proves spec1
	edge1 := knowledge.NewEdge(knowledge.EdgeProves, "proof-001", "spec-001")
	edge1.Weight = 1.0
	if err := graph.AddEdge(edge1); err != nil {
		t.Fatalf("failed to add edge1: %v", err)
	}

	// Add spec node 2: similar spec with different bound
	spec2 := knowledge.NewNode(knowledge.NodeSpec, "nat_bound_200_spec")
	spec2.ID = "spec-002"
	spec2Content := knowledge.SpecContent{
		State:  "Nat",
		Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":200}]}`),
		Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":201}]}`),
		Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
		Metric: json.RawMessage(`{"op":"sub","args":[{"lit":200},{"var":"x"}]}`),
	}
	if err := spec2.SetContent(spec2Content); err != nil {
		t.Fatalf("failed to set spec2 content: %v", err)
	}
	if err := graph.AddNode(spec2); err != nil {
		t.Fatalf("failed to add spec2: %v", err)
	}

	// Add proof for spec2
	proof2 := knowledge.NewNode(knowledge.NodeProof, "proof_nat_bound_200")
	proof2.ID = "proof-002"
	proof2Content := knowledge.ProofContent{
		Tactics:    []string{"simp", "omega"},
		LeanCode:   "theorem nat_bound_200 : x <= 200 -> x < 201 := by simp; omega",
		Success:    true,
		DurationMs: 30,
	}
	if err := proof2.SetContent(proof2Content); err != nil {
		t.Fatalf("failed to set proof2 content: %v", err)
	}
	if err := graph.AddNode(proof2); err != nil {
		t.Fatalf("failed to add proof2: %v", err)
	}

	// Add edge: proof2 proves spec2
	edge2 := knowledge.NewEdge(knowledge.EdgeProves, "proof-002", "spec-002")
	edge2.Weight = 1.0
	if err := graph.AddEdge(edge2); err != nil {
		t.Fatalf("failed to add edge2: %v", err)
	}

	// Add a failed proof for testing
	failedProof := knowledge.NewNode(knowledge.NodeProof, "failed_proof")
	failedProof.ID = "proof-003"
	failedProofContent := knowledge.ProofContent{
		Tactics:    []string{"sorry"},
		Success:    false,
		DurationMs: 10,
	}
	if err := failedProof.SetContent(failedProofContent); err != nil {
		t.Fatalf("failed to set failedProof content: %v", err)
	}
	if err := graph.AddNode(failedProof); err != nil {
		t.Fatalf("failed to add failedProof: %v", err)
	}

	// Add spec with different state type (for structural diff test)
	spec3 := knowledge.NewNode(knowledge.NodeSpec, "int_spec")
	spec3.ID = "spec-003"
	spec3Content := knowledge.SpecContent{
		State: "Int",
		Inv:   json.RawMessage(`{"op":"ge","args":[{"var":"x"},{"lit":0}]}`),
		Goal:  json.RawMessage(`{"op":"gt","args":[{"var":"x"},{"lit":-1}]}`),
	}
	if err := spec3.SetContent(spec3Content); err != nil {
		t.Fatalf("failed to set spec3 content: %v", err)
	}
	if err := graph.AddNode(spec3); err != nil {
		t.Fatalf("failed to add spec3: %v", err)
	}

	return graph
}

func TestNewProofTransferEngine(t *testing.T) {
	t.Run("with graph", func(t *testing.T) {
		graph := knowledge.NewGraphStore()
		engine := NewProofTransferEngine(graph, 0.7)

		if engine.KnowledgeGraph != graph {
			t.Error("expected graph to be set")
		}
		if engine.Query == nil {
			t.Error("expected query to be initialized")
		}
		if engine.Threshold != 0.7 {
			t.Errorf("expected threshold 0.7, got %f", engine.Threshold)
		}
		if engine.Ranker == nil {
			t.Error("expected ranker to be initialized")
		}
	})

	t.Run("without graph", func(t *testing.T) {
		engine := NewProofTransferEngine(nil, 0.8)

		if engine.KnowledgeGraph != nil {
			t.Error("expected graph to be nil")
		}
		if engine.Query != nil {
			t.Error("expected query to be nil")
		}
		if engine.Threshold != 0.8 {
			t.Errorf("expected threshold 0.8, got %f", engine.Threshold)
		}
	})

	t.Run("default threshold", func(t *testing.T) {
		engine := NewProofTransferEngine(nil, 0)

		if engine.Threshold != 0.7 {
			t.Errorf("expected default threshold 0.7, got %f", engine.Threshold)
		}
	})
}

func TestNewProofTransferEngineWithConfig(t *testing.T) {
	graph := knowledge.NewGraphStore()
	ranker := &CandidateRanker{SimilarityWeight: 0.5}

	engine := NewProofTransferEngineWithConfig(graph, EngineConfig{
		Threshold:     0.85,
		MaxCandidates: 20,
		Ranker:        ranker,
	})

	if engine.Threshold != 0.85 {
		t.Errorf("expected threshold 0.85, got %f", engine.Threshold)
	}
	if engine.MaxCandidates != 20 {
		t.Errorf("expected maxCandidates 20, got %d", engine.MaxCandidates)
	}
	if engine.Ranker != ranker {
		t.Error("expected custom ranker to be set")
	}
}

func TestFindTransferableProof(t *testing.T) {
	graph := setupTestGraph(t)
	engine := NewProofTransferEngine(graph, 0.3) // Lower threshold for testing

	t.Run("find similar proof", func(t *testing.T) {
		// Target spec similar to spec-001
		targetSpec := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		candidate, err := engine.FindTransferableProof(targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if candidate == nil {
			t.Fatal("expected to find a candidate")
		}
		if candidate.ProofContent == nil {
			t.Error("expected proof content to be populated")
		}
		if !candidate.ProofContent.Success {
			t.Error("expected successful proof")
		}
	})

	t.Run("no graph configured", func(t *testing.T) {
		noGraphEngine := NewProofTransferEngine(nil, 0.7)

		targetSpec := &knowledge.SpecContent{State: "Nat"}
		_, err := noGraphEngine.FindTransferableProof(targetSpec)
		if err == nil {
			t.Error("expected error when no graph configured")
		}
	})

	t.Run("nil target spec", func(t *testing.T) {
		_, err := engine.FindTransferableProof(nil)
		if err == nil {
			t.Error("expected error for nil target spec")
		}
	})

	t.Run("no matching candidates", func(t *testing.T) {
		engine := NewProofTransferEngine(graph, 0.99) // Very high threshold

		targetSpec := &knowledge.SpecContent{
			State: "CompletelyDifferentType",
			Inv:   json.RawMessage(`{"completely":"different"}`),
		}

		candidate, err := engine.FindTransferableProof(targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if candidate != nil {
			t.Error("expected no candidate for very different spec")
		}
	})
}

func TestAdaptProof(t *testing.T) {
	graph := setupTestGraph(t)
	engine := NewProofTransferEngine(graph, 0.3)

	t.Run("trivial adaptation", func(t *testing.T) {
		sourceSpec := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		targetSpec := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		proofNode := knowledge.NewNode(knowledge.NodeProof, "test_proof")
		proofNode.ID = "test-proof-001"
		proofContent := knowledge.ProofContent{
			Tactics: []string{"simp", "omega"},
			Success: true,
		}
		proofNode.SetContent(proofContent)

		specNode := knowledge.NewNode(knowledge.NodeSpec, "test_spec")
		specNode.ID = "test-spec-001"
		specNode.SetContent(sourceSpec)

		candidate := &TransferCandidate{
			ProofNode:    proofNode,
			SpecNode:     specNode,
			ProofContent: &proofContent,
			SpecContent:  sourceSpec,
			Similarity:   1.0,
		}

		result, err := engine.AdaptProof(candidate, targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Success {
			t.Error("expected successful adaptation")
		}
		if result.TransferApproach != "direct_transfer" {
			t.Errorf("expected direct_transfer, got %s", result.TransferApproach)
		}
		if result.Confidence < 0.9 {
			t.Errorf("expected high confidence, got %f", result.Confidence)
		}
		if len(result.AdaptedTactics) == 0 {
			t.Error("expected adapted tactics")
		}
	})

	t.Run("minor adaptation", func(t *testing.T) {
		sourceSpec := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
		}

		targetSpec := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":200}]}`), // Changed
			Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":201}]}`), // Changed
		}

		proofContent := knowledge.ProofContent{
			Tactics:  []string{"simp", "omega"},
			LeanCode: "theorem test : x <= 100 -> x < 101 := by simp; omega",
			Success:  true,
		}

		specNode := knowledge.NewNode(knowledge.NodeSpec, "minor_spec")
		specNode.ID = "minor-spec-001"

		candidate := &TransferCandidate{
			SpecNode:     specNode,
			ProofContent: &proofContent,
			SpecContent:  sourceSpec,
			Similarity:   0.85,
		}

		result, err := engine.AdaptProof(candidate, targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Success {
			t.Error("expected successful adaptation")
		}
		if result.TransferApproach != "adapt_tactics" {
			t.Errorf("expected adapt_tactics, got %s", result.TransferApproach)
		}
		if len(result.AdaptedTactics) < len(proofContent.Tactics) {
			t.Error("expected at least as many adapted tactics as original")
		}
	})

	t.Run("structural change", func(t *testing.T) {
		sourceSpec := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le"}`),
		}

		targetSpec := &knowledge.SpecContent{
			State: "Int", // Different state type
			Inv:   json.RawMessage(`{"op":"ge"}`),
		}

		proofContent := knowledge.ProofContent{
			Tactics: []string{"simp"},
			Success: true,
		}

		candidate := &TransferCandidate{
			ProofContent: &proofContent,
			SpecContent:  sourceSpec,
			Similarity:   0.5,
		}

		result, err := engine.AdaptProof(candidate, targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Success {
			t.Error("expected unsuccessful adaptation for structural change")
		}
		if result.TransferApproach != "new_proof_required" {
			t.Errorf("expected new_proof_required, got %s", result.TransferApproach)
		}
		if len(result.Warnings) == 0 {
			t.Error("expected warnings for structural change")
		}
	})

	t.Run("nil source candidate", func(t *testing.T) {
		targetSpec := &knowledge.SpecContent{State: "Nat"}
		_, err := engine.AdaptProof(nil, targetSpec)
		if err == nil {
			t.Error("expected error for nil source")
		}
	})

	t.Run("nil target spec", func(t *testing.T) {
		candidate := &TransferCandidate{
			ProofContent: &knowledge.ProofContent{Tactics: []string{"simp"}},
		}
		_, err := engine.AdaptProof(candidate, nil)
		if err == nil {
			t.Error("expected error for nil target spec")
		}
	})

	t.Run("no tactics in source", func(t *testing.T) {
		candidate := &TransferCandidate{
			ProofContent: &knowledge.ProofContent{
				Tactics: []string{},
				Success: true,
			},
			SpecContent: &knowledge.SpecContent{State: "Nat"},
		}
		targetSpec := &knowledge.SpecContent{State: "Nat"}

		result, err := engine.AdaptProof(candidate, targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Success {
			t.Error("expected unsuccessful adaptation with no tactics")
		}
		if len(result.Warnings) == 0 {
			t.Error("expected warning about no tactics")
		}
	})
}

func TestTransfer(t *testing.T) {
	graph := setupTestGraph(t)
	engine := NewProofTransferEngine(graph, 0.3)

	t.Run("successful transfer", func(t *testing.T) {
		targetSpec := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		result, err := engine.Transfer(targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Success {
			t.Errorf("expected successful transfer, got approach: %s", result.TransferApproach)
		}
		if len(result.AdaptedTactics) == 0 {
			t.Error("expected adapted tactics")
		}
	})

	t.Run("no candidate found", func(t *testing.T) {
		highThresholdEngine := NewProofTransferEngine(graph, 0.99)

		targetSpec := &knowledge.SpecContent{
			State: "CompletelyDifferentType",
		}

		result, err := highThresholdEngine.Transfer(targetSpec)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Success {
			t.Error("expected unsuccessful transfer when no candidate found")
		}
		if result.TransferApproach != "no_candidate_found" {
			t.Errorf("expected no_candidate_found, got %s", result.TransferApproach)
		}
	})
}

func TestSetThreshold(t *testing.T) {
	engine := NewProofTransferEngine(nil, 0.7)

	engine.SetThreshold(0.9)
	if engine.Threshold != 0.9 {
		t.Errorf("expected threshold 0.9, got %f", engine.Threshold)
	}

	// Invalid values should be ignored
	engine.SetThreshold(0)
	if engine.Threshold != 0.9 {
		t.Error("threshold should not change for value 0")
	}

	engine.SetThreshold(1.5)
	if engine.Threshold != 0.9 {
		t.Error("threshold should not change for value > 1.0")
	}

	engine.SetThreshold(-0.5)
	if engine.Threshold != 0.9 {
		t.Error("threshold should not change for negative value")
	}
}

func TestSetMaxCandidates(t *testing.T) {
	engine := NewProofTransferEngine(nil, 0.7)

	engine.SetMaxCandidates(20)
	if engine.MaxCandidates != 20 {
		t.Errorf("expected maxCandidates 20, got %d", engine.MaxCandidates)
	}

	// Invalid values should be ignored
	engine.SetMaxCandidates(0)
	if engine.MaxCandidates != 20 {
		t.Error("maxCandidates should not change for value 0")
	}

	engine.SetMaxCandidates(-5)
	if engine.MaxCandidates != 20 {
		t.Error("maxCandidates should not change for negative value")
	}
}
