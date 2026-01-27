package knowledge

import (
	"encoding/json"
	"testing"
)

func TestNewQuery(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)
	if q == nil {
		t.Fatal("expected non-nil query")
	}
	if q.store != gs {
		t.Error("expected query store to match provided store")
	}
}

func TestQuery_FindSimilarSpecs_ExactMatch(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add a spec node
	node := NewNode(NodeSpec, "test-spec")
	node.ID = "spec-001"
	specContent := SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
		Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
	}
	node.SetContent(specContent)
	gs.AddNode(node)

	// Query with same content
	results := q.FindSimilarSpecs(&specContent, 10)
	if len(results) != 1 {
		t.Errorf("expected 1 result for exact match, got %d", len(results))
	}
	// Score includes: state(0.4) + inv(0.15*1.0) + goal(0.2*1.0) = 0.75
	if len(results) > 0 && results[0].Score < 0.7 {
		t.Errorf("expected similarity score >= 0.7 for exact match, got %f", results[0].Score)
	}
}

func TestQuery_FindSimilarSpecs_StateMatch(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add specs with same state type
	node1 := NewNode(NodeSpec, "nat-spec-1")
	node1.ID = "spec-001"
	node1.SetContent(SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le"}`),
	})
	gs.AddNode(node1)

	node2 := NewNode(NodeSpec, "nat-spec-2")
	node2.ID = "spec-002"
	node2.SetContent(SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"gt"}`),
	})
	gs.AddNode(node2)

	node3 := NewNode(NodeSpec, "string-spec")
	node3.ID = "spec-003"
	node3.SetContent(SpecContent{
		State: "String",
		Inv:   json.RawMessage(`{"op":"len"}`),
	})
	gs.AddNode(node3)

	// Query for Nat specs
	results := q.FindSimilarSpecs(&SpecContent{State: "Nat"}, 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results for Nat state, got %d", len(results))
	}

	// All results should have positive score (state match gives 0.4)
	for _, r := range results {
		if r.Score < 0.4 {
			t.Errorf("expected score >= 0.4 for state match, got %f", r.Score)
		}
	}
}

func TestQuery_FindSimilarSpecs_Limit(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add multiple specs
	for i := 0; i < 10; i++ {
		node := NewNode(NodeSpec, "spec")
		node.ID = "spec-" + string(rune('a'+i))
		node.SetContent(SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le"}`),
		})
		gs.AddNode(node)
	}

	// Query with limit
	results := q.FindSimilarSpecs(&SpecContent{State: "Nat"}, 3)
	if len(results) != 3 {
		t.Errorf("expected 3 results with limit, got %d", len(results))
	}
}

func TestQuery_FindSimilarSpecs_NoMatch(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add spec with different state
	node := NewNode(NodeSpec, "string-spec")
	node.ID = "spec-001"
	node.SetContent(SpecContent{
		State: "String",
	})
	gs.AddNode(node)

	// Query for unrelated spec
	results := q.FindSimilarSpecs(&SpecContent{State: "Float"}, 10)
	// May still get results with low scores from IR similarity
	for _, r := range results {
		if r.Score > 0.5 {
			t.Errorf("expected low similarity for unrelated spec, got %f", r.Score)
		}
	}
}

func TestQuery_FindProofsForSpec(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add spec
	specNode := NewNode(NodeSpec, "target-spec")
	specNode.ID = "spec-001"
	specNode.SetContent(SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le"}`),
		Goal:  json.RawMessage(`{"op":"lt"}`),
	})
	gs.AddNode(specNode)

	// Add successful proof
	proofNode := NewNode(NodeProof, "successful-proof")
	proofNode.ID = "proof-001"
	proofNode.SetContent(ProofContent{
		Tactics:    []string{"simp", "omega"},
		Success:    true,
		DurationMs: 100,
	})
	gs.AddNode(proofNode)

	// Add failed proof
	failedProof := NewNode(NodeProof, "failed-proof")
	failedProof.ID = "proof-002"
	failedProof.SetContent(ProofContent{
		Tactics:    []string{"auto"},
		Success:    false,
		DurationMs: 50,
	})
	gs.AddNode(failedProof)

	// Add edges
	edge1 := NewEdge(EdgeProves, "proof-001", "spec-001")
	edge1.ID = "edge-001"
	edge1.Weight = 1.0
	gs.AddEdge(edge1)

	edge2 := NewEdge(EdgeProves, "proof-002", "spec-001")
	edge2.ID = "edge-002"
	edge2.Weight = 0.5
	gs.AddEdge(edge2)

	// Query for proofs
	results := q.FindProofsForSpec(&SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le"}`),
		Goal:  json.RawMessage(`{"op":"lt"}`),
	}, 10)

	// Should only include successful proof
	if len(results) != 1 {
		t.Errorf("expected 1 successful proof, got %d", len(results))
	}
	if len(results) > 0 && results[0].Node.ID != "proof-001" {
		t.Error("expected successful proof to be returned")
	}
}

func TestQuery_FindProofsForSpec_NoProofs(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add spec without proofs
	specNode := NewNode(NodeSpec, "unproven-spec")
	specNode.ID = "spec-001"
	specNode.SetContent(SpecContent{State: "Nat"})
	gs.AddNode(specNode)

	results := q.FindProofsForSpec(&SpecContent{State: "Nat"}, 10)
	if len(results) != 0 {
		t.Errorf("expected 0 proofs, got %d", len(results))
	}
}

func TestQuery_FindReusableLemmas(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add lemma with matching domain
	lemma1 := NewNode(NodeLemma, "nat-lemma")
	lemma1.ID = "lemma-001"
	lemma1.SetContent(LemmaContent{
		Statement: "forall n : Nat, n >= 0",
		Domains:   []string{"Nat", "natural"},
	})
	gs.AddNode(lemma1)

	// Add lemma with different domain
	lemma2 := NewNode(NodeLemma, "string-lemma")
	lemma2.ID = "lemma-002"
	lemma2.SetContent(LemmaContent{
		Statement: "forall s : String, len s >= 0",
		Domains:   []string{"String"},
	})
	gs.AddNode(lemma2)

	// Query for Nat domain
	results := q.FindReusableLemmas(&SpecContent{State: "Nat"}, 10)
	if len(results) != 1 {
		t.Errorf("expected 1 lemma for Nat domain, got %d", len(results))
	}
	if len(results) > 0 && results[0].Node.ID != "lemma-001" {
		t.Error("expected nat-lemma to be returned")
	}
}

func TestQuery_FindReusableLemmas_DomainAlias(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add lemma with "natural" domain (alias for Nat)
	// The lemma statement must contain "nat" keyword for relevance scoring
	lemma := NewNode(NodeLemma, "natural-lemma")
	lemma.ID = "lemma-001"
	lemma.SetContent(LemmaContent{
		Statement: "forall n : nat, n + 0 = n",
		Domains:   []string{"natural"},
	})
	gs.AddNode(lemma)

	// Query with "Nat" state should match "natural" domain
	results := q.FindReusableLemmas(&SpecContent{State: "Nat"}, 10)
	if len(results) != 1 {
		t.Errorf("expected 1 lemma matching Nat/natural alias, got %d", len(results))
	}
}

func TestQuery_FindDerivedCandidates(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Create candidates
	cand1 := NewNode(NodeCandidate, "original")
	cand1.ID = "cand-001"
	cand2 := NewNode(NodeCandidate, "derived1")
	cand2.ID = "cand-002"
	cand3 := NewNode(NodeCandidate, "derived2")
	cand3.ID = "cand-003"
	gs.AddNode(cand1)
	gs.AddNode(cand2)
	gs.AddNode(cand3)

	// cand2 derived from cand1
	edge1 := NewEdge(EdgeDerivedFrom, "cand-002", "cand-001")
	edge1.ID = "edge-001"
	gs.AddEdge(edge1)

	// cand3 derived from cand1
	edge2 := NewEdge(EdgeDerivedFrom, "cand-003", "cand-001")
	edge2.ID = "edge-002"
	gs.AddEdge(edge2)

	derived := q.FindDerivedCandidates("cand-001")
	if len(derived) != 2 {
		t.Errorf("expected 2 derived candidates, got %d", len(derived))
	}
}

func TestQuery_FindGeneralizations(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Create node hierarchy: spec -> general1 -> general2
	spec := NewNode(NodeSpec, "specific")
	spec.ID = "spec-001"
	general1 := NewNode(NodeSpec, "general1")
	general1.ID = "spec-002"
	general2 := NewNode(NodeSpec, "general2")
	general2.ID = "spec-003"
	gs.AddNode(spec)
	gs.AddNode(general1)
	gs.AddNode(general2)

	// spec generalizes to general1
	edge1 := NewEdge(EdgeGeneralizes, "spec-001", "spec-002")
	edge1.ID = "edge-001"
	edge1.Weight = 0.9
	gs.AddEdge(edge1)

	// general1 generalizes to general2
	edge2 := NewEdge(EdgeGeneralizes, "spec-002", "spec-003")
	edge2.ID = "edge-002"
	edge2.Weight = 0.8
	gs.AddEdge(edge2)

	results := q.FindGeneralizations("spec-001", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 generalizations (direct + transitive), got %d", len(results))
	}

	// Direct should have higher score
	var directScore, transitiveScore float64
	for _, r := range results {
		if r.MatchReason == "direct generalization" {
			directScore = r.Score
		} else if r.MatchReason == "transitive generalization" {
			transitiveScore = r.Score
		}
	}
	if directScore <= transitiveScore {
		t.Error("expected direct generalization to have higher score than transitive")
	}
}

func TestQuery_TraverseDependencies(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Create dependency chain: node1 -> dep1 -> dep2 -> dep3
	node1 := NewNode(NodeSpec, "root")
	node1.ID = "node-001"
	dep1 := NewNode(NodeLemma, "dep1")
	dep1.ID = "node-002"
	dep2 := NewNode(NodeLemma, "dep2")
	dep2.ID = "node-003"
	dep3 := NewNode(NodeLemma, "dep3")
	dep3.ID = "node-004"
	gs.AddNode(node1)
	gs.AddNode(dep1)
	gs.AddNode(dep2)
	gs.AddNode(dep3)

	edge1 := NewEdge(EdgeDependsOn, "node-001", "node-002")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeDependsOn, "node-002", "node-003")
	edge2.ID = "edge-002"
	edge3 := NewEdge(EdgeUses, "node-003", "node-004")
	edge3.ID = "edge-003"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)
	gs.AddEdge(edge3)

	// Traverse with sufficient depth - should get all 3 dependencies
	deps := q.TraverseDependencies("node-001", 10)
	if len(deps) != 3 {
		t.Errorf("expected 3 dependencies with large depth, got %d", len(deps))
	}

	// Verify correct nodes are found
	foundIDs := make(map[string]bool)
	for _, d := range deps {
		foundIDs[d.ID] = true
	}
	if !foundIDs["node-002"] || !foundIDs["node-003"] || !foundIDs["node-004"] {
		t.Error("expected all dependency nodes to be found")
	}
}

func TestQuery_SemanticSearch(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	// Add nodes with embeddings
	node1 := NewNode(NodeSpec, "spec1")
	node1.ID = "node-001"
	node1.Embedding = []float64{1.0, 0.0, 0.0}
	gs.AddNode(node1)

	node2 := NewNode(NodeSpec, "spec2")
	node2.ID = "node-002"
	node2.Embedding = []float64{0.9, 0.1, 0.0}
	gs.AddNode(node2)

	node3 := NewNode(NodeSpec, "spec3")
	node3.ID = "node-003"
	node3.Embedding = []float64{0.0, 1.0, 0.0}
	gs.AddNode(node3)

	node4 := NewNode(NodeSpec, "spec4-no-embedding")
	node4.ID = "node-004"
	// No embedding
	gs.AddNode(node4)

	// Query with vector similar to node1
	queryEmbedding := []float64{1.0, 0.0, 0.0}
	results := q.SemanticSearch(queryEmbedding, NodeSpec, 10)

	if len(results) != 3 {
		t.Errorf("expected 3 results (excluding node without embedding), got %d", len(results))
	}

	// First result should be node1 (exact match)
	if len(results) > 0 && results[0].Node.ID != "node-001" {
		t.Errorf("expected first result to be node-001, got %s", results[0].Node.ID)
	}
	if len(results) > 0 && results[0].Score != 1.0 {
		t.Errorf("expected exact match score 1.0, got %f", results[0].Score)
	}
}

func TestQuery_SemanticSearch_Limit(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	for i := 0; i < 10; i++ {
		node := NewNode(NodeSpec, "spec")
		node.ID = "node-" + string(rune('a'+i))
		node.Embedding = []float64{1.0, 0.0, 0.0}
		gs.AddNode(node)
	}

	results := q.SemanticSearch([]float64{1.0, 0.0, 0.0}, NodeSpec, 3)
	if len(results) != 3 {
		t.Errorf("expected 3 results with limit, got %d", len(results))
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float64
		b        []float64
		expected float64
	}{
		{
			name:     "identical vectors",
			a:        []float64{1.0, 0.0, 0.0},
			b:        []float64{1.0, 0.0, 0.0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float64{1.0, 0.0, 0.0},
			b:        []float64{0.0, 1.0, 0.0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float64{1.0, 0.0, 0.0},
			b:        []float64{-1.0, 0.0, 0.0},
			expected: -1.0,
		},
		{
			name:     "different lengths",
			a:        []float64{1.0, 0.0},
			b:        []float64{1.0, 0.0, 0.0},
			expected: 0.0,
		},
		{
			name:     "empty vectors",
			a:        []float64{},
			b:        []float64{},
			expected: 0.0,
		},
		{
			name:     "zero vector a",
			a:        []float64{0.0, 0.0, 0.0},
			b:        []float64{1.0, 0.0, 0.0},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cosineSimilarity(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestJsonSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []byte
		b        []byte
		minScore float64
		maxScore float64
	}{
		{
			name:     "identical",
			a:        []byte(`{"op":"le","args":[1,2]}`),
			b:        []byte(`{"op":"le","args":[1,2]}`),
			minScore: 1.0,
			maxScore: 1.0,
		},
		{
			name:     "similar",
			a:        []byte(`{"op":"le","args":[1,2]}`),
			b:        []byte(`{"op":"le","args":[1,3]}`),
			minScore: 0.5,
			maxScore: 1.0,
		},
		{
			name:     "different",
			a:        []byte(`{"op":"le"}`),
			b:        []byte(`{"op":"gt"}`),
			minScore: 0.0,
			maxScore: 0.5,
		},
		{
			name:     "empty a",
			a:        []byte{},
			b:        []byte(`{"op":"le"}`),
			minScore: 0.0,
			maxScore: 0.0,
		},
		{
			name:     "empty b",
			a:        []byte(`{"op":"le"}`),
			b:        []byte{},
			minScore: 0.0,
			maxScore: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := jsonSimilarity(tt.a, tt.b)
			if result < tt.minScore || result > tt.maxScore {
				t.Errorf("expected score between %f and %f, got %f", tt.minScore, tt.maxScore, result)
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "simple words",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "with numbers",
			input:    "test123 abc456",
			expected: []string{"test123", "abc456"},
		},
		{
			name:     "json-like",
			input:    `{"op":"le","args":[1,2]}`,
			expected: []string{"op", "le", "args", "1", "2"},
		},
		{
			name:     "empty",
			input:    "",
			expected: nil,
		},
		{
			name:     "only punctuation",
			input:    "!@#$%^&*()",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenize(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d tokens, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for i, tok := range result {
				if tok != tt.expected[i] {
					t.Errorf("token %d: expected '%s', got '%s'", i, tt.expected[i], tok)
				}
			}
		})
	}
}

func TestQuery_ComputeSpecSimilarity(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	tests := []struct {
		name     string
		a        *SpecContent
		b        *SpecContent
		minScore float64
		maxScore float64
	}{
		{
			name: "identical",
			a: &SpecContent{
				State: "Nat",
				Inv:   json.RawMessage(`{"op":"le"}`),
				Goal:  json.RawMessage(`{"op":"lt"}`),
			},
			b: &SpecContent{
				State: "Nat",
				Inv:   json.RawMessage(`{"op":"le"}`),
				Goal:  json.RawMessage(`{"op":"lt"}`),
			},
			// Score: state(0.4) + inv(0.15*1.0) + goal(0.2*1.0) = 0.75
			minScore: 0.7,
			maxScore: 0.8,
		},
		{
			name: "same state only",
			a: &SpecContent{
				State: "Nat",
				Inv:   json.RawMessage(`{"op":"le"}`),
			},
			b: &SpecContent{
				State: "Nat",
				Inv:   json.RawMessage(`{"op":"gt"}`),
			},
			minScore: 0.4,
			maxScore: 0.7,
		},
		{
			name: "different state",
			a: &SpecContent{
				State: "Nat",
			},
			b: &SpecContent{
				State: "String",
			},
			minScore: 0.0,
			maxScore: 0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := q.computeSpecSimilarity(tt.a, tt.b)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("expected score between %f and %f, got %f", tt.minScore, tt.maxScore, score)
			}
		})
	}
}

func TestQuery_DomainMatches(t *testing.T) {
	gs := NewGraphStore()
	q := NewQuery(gs)

	tests := []struct {
		name      string
		stateType string
		domains   []string
		expected  bool
	}{
		{
			name:      "exact match",
			stateType: "Nat",
			domains:   []string{"Nat", "Int"},
			expected:  true,
		},
		{
			name:      "case insensitive",
			stateType: "NAT",
			domains:   []string{"nat", "int"},
			expected:  true,
		},
		{
			name:      "natural alias",
			stateType: "Nat",
			domains:   []string{"natural"},
			expected:  true,
		},
		{
			name:      "arithmetic alias",
			stateType: "Nat",
			domains:   []string{"arithmetic"},
			expected:  true,
		},
		{
			name:      "no match",
			stateType: "String",
			domains:   []string{"Nat", "Int"},
			expected:  false,
		},
		{
			name:      "empty domains",
			stateType: "Nat",
			domains:   []string{},
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := q.domainMatches(tt.stateType, tt.domains)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
