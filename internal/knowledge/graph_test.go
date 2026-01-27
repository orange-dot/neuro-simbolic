package knowledge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewGraphStore(t *testing.T) {
	gs := NewGraphStore()
	if gs == nil {
		t.Fatal("expected non-nil graph store")
	}
	if gs.nodes == nil {
		t.Error("expected non-nil nodes map")
	}
	if gs.edges == nil {
		t.Error("expected non-nil edges map")
	}
	if gs.outEdges == nil {
		t.Error("expected non-nil outEdges map")
	}
	if gs.inEdges == nil {
		t.Error("expected non-nil inEdges map")
	}
}

func TestNewPersistentGraphStore(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "graph_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	graphPath := filepath.Join(tmpDir, "graph.json")

	gs, err := NewPersistentGraphStore(graphPath)
	if err != nil {
		t.Fatalf("failed to create persistent graph store: %v", err)
	}
	if gs == nil {
		t.Fatal("expected non-nil graph store")
	}
	if gs.path != graphPath {
		t.Errorf("expected path '%s', got '%s'", graphPath, gs.path)
	}
}

func TestNewPersistentGraphStore_LoadExisting(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "graph_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	graphPath := filepath.Join(tmpDir, "graph.json")

	// Create first graph and add nodes
	gs1, err := NewPersistentGraphStore(graphPath)
	if err != nil {
		t.Fatalf("failed to create first graph store: %v", err)
	}
	node := NewNode(NodeSpec, "test-spec")
	node.ID = "node-001"
	gs1.AddNode(node)
	gs1.Save()

	// Create second graph - should load existing
	gs2, err := NewPersistentGraphStore(graphPath)
	if err != nil {
		t.Fatalf("failed to create second graph store: %v", err)
	}

	loadedNode := gs2.GetNode("node-001")
	if loadedNode == nil {
		t.Error("expected to find loaded node")
	}
	if loadedNode != nil && loadedNode.Name != "test-spec" {
		t.Errorf("expected name 'test-spec', got '%s'", loadedNode.Name)
	}
}

func TestGraphStore_AddNode(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "test-spec")
	node.ID = "node-001"
	err := gs.AddNode(node)
	if err != nil {
		t.Fatalf("failed to add node: %v", err)
	}

	retrieved := gs.GetNode("node-001")
	if retrieved == nil {
		t.Fatal("expected to find node")
	}
	if retrieved.Name != "test-spec" {
		t.Errorf("expected name 'test-spec', got '%s'", retrieved.Name)
	}
	if retrieved.Type != NodeSpec {
		t.Errorf("expected type NodeSpec, got %s", retrieved.Type)
	}
}

func TestGraphStore_AddNode_GeneratesID(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "test-spec")
	node.ID = "" // Clear ID
	err := gs.AddNode(node)
	if err != nil {
		t.Fatalf("failed to add node: %v", err)
	}

	if node.ID == "" {
		t.Error("expected ID to be generated")
	}
}

func TestGraphStore_GetNode_NotFound(t *testing.T) {
	gs := NewGraphStore()

	node := gs.GetNode("nonexistent")
	if node != nil {
		t.Error("expected nil for non-existent node")
	}
}

func TestGraphStore_UpdateNode(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "original-name")
	node.ID = "node-001"
	gs.AddNode(node)

	// Update the node
	node.Name = "updated-name"
	originalUpdatedAt := node.UpdatedAt
	time.Sleep(10 * time.Millisecond)
	err := gs.UpdateNode(node)
	if err != nil {
		t.Fatalf("failed to update node: %v", err)
	}

	retrieved := gs.GetNode("node-001")
	if retrieved.Name != "updated-name" {
		t.Errorf("expected name 'updated-name', got '%s'", retrieved.Name)
	}
	if !retrieved.UpdatedAt.After(originalUpdatedAt) {
		t.Error("expected UpdatedAt to be updated")
	}
}

func TestGraphStore_UpdateNode_NotFound(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "test")
	node.ID = "nonexistent"

	err := gs.UpdateNode(node)
	if err == nil {
		t.Error("expected error for non-existent node")
	}
}

func TestGraphStore_DeleteNode(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "test-spec")
	node.ID = "node-001"
	gs.AddNode(node)

	err := gs.DeleteNode("node-001")
	if err != nil {
		t.Fatalf("failed to delete node: %v", err)
	}

	retrieved := gs.GetNode("node-001")
	if retrieved != nil {
		t.Error("expected node to be deleted")
	}
}

func TestGraphStore_DeleteNode_NotFound(t *testing.T) {
	gs := NewGraphStore()

	err := gs.DeleteNode("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent node")
	}
}

func TestGraphStore_DeleteNode_RemovesEdges(t *testing.T) {
	gs := NewGraphStore()

	// Create nodes
	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"
	node3 := NewNode(NodeLemma, "lemma")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	// Create edges
	edge1 := NewEdge(EdgeProves, "node-002", "node-001")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeUses, "node-001", "node-003")
	edge2.ID = "edge-002"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)

	// Delete middle node
	err := gs.DeleteNode("node-001")
	if err != nil {
		t.Fatalf("failed to delete node: %v", err)
	}

	// Verify edges are removed
	if gs.GetEdge("edge-001") != nil {
		t.Error("expected edge-001 to be deleted with node")
	}
	if gs.GetEdge("edge-002") != nil {
		t.Error("expected edge-002 to be deleted with node")
	}
}

func TestGraphStore_AddEdge(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"
	gs.AddNode(node1)
	gs.AddNode(node2)

	edge := NewEdge(EdgeProves, "node-002", "node-001")
	edge.ID = "edge-001"
	edge.Weight = 0.9

	err := gs.AddEdge(edge)
	if err != nil {
		t.Fatalf("failed to add edge: %v", err)
	}

	retrieved := gs.GetEdge("edge-001")
	if retrieved == nil {
		t.Fatal("expected to find edge")
	}
	if retrieved.Type != EdgeProves {
		t.Errorf("expected type EdgeProves, got %s", retrieved.Type)
	}
	if retrieved.FromID != "node-002" {
		t.Errorf("expected FromID 'node-002', got '%s'", retrieved.FromID)
	}
	if retrieved.ToID != "node-001" {
		t.Errorf("expected ToID 'node-001', got '%s'", retrieved.ToID)
	}
	if retrieved.Weight != 0.9 {
		t.Errorf("expected weight 0.9, got %f", retrieved.Weight)
	}
}

func TestGraphStore_AddEdge_SourceNotFound(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "spec")
	node.ID = "node-001"
	gs.AddNode(node)

	edge := NewEdge(EdgeProves, "nonexistent", "node-001")
	err := gs.AddEdge(edge)
	if err == nil {
		t.Error("expected error for non-existent source node")
	}
}

func TestGraphStore_AddEdge_TargetNotFound(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeProof, "proof")
	node.ID = "node-001"
	gs.AddNode(node)

	edge := NewEdge(EdgeProves, "node-001", "nonexistent")
	err := gs.AddEdge(edge)
	if err == nil {
		t.Error("expected error for non-existent target node")
	}
}

func TestGraphStore_GetEdge_NotFound(t *testing.T) {
	gs := NewGraphStore()

	edge := gs.GetEdge("nonexistent")
	if edge != nil {
		t.Error("expected nil for non-existent edge")
	}
}

func TestGraphStore_DeleteEdge(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"
	gs.AddNode(node1)
	gs.AddNode(node2)

	edge := NewEdge(EdgeProves, "node-002", "node-001")
	edge.ID = "edge-001"
	gs.AddEdge(edge)

	err := gs.DeleteEdge("edge-001")
	if err != nil {
		t.Fatalf("failed to delete edge: %v", err)
	}

	if gs.GetEdge("edge-001") != nil {
		t.Error("expected edge to be deleted")
	}

	// Verify edge indices are updated
	outEdges := gs.GetOutgoingEdges("node-002")
	for _, e := range outEdges {
		if e.ID == "edge-001" {
			t.Error("deleted edge should not be in outEdges")
		}
	}
	inEdges := gs.GetIncomingEdges("node-001")
	for _, e := range inEdges {
		if e.ID == "edge-001" {
			t.Error("deleted edge should not be in inEdges")
		}
	}
}

func TestGraphStore_DeleteEdge_NotFound(t *testing.T) {
	gs := NewGraphStore()

	err := gs.DeleteEdge("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent edge")
	}
}

func TestGraphStore_GetOutgoingEdges(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"
	node3 := NewNode(NodeLemma, "lemma")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	edge1 := NewEdge(EdgeDependsOn, "node-001", "node-002")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeUses, "node-001", "node-003")
	edge2.ID = "edge-002"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)

	outEdges := gs.GetOutgoingEdges("node-001")
	if len(outEdges) != 2 {
		t.Errorf("expected 2 outgoing edges, got %d", len(outEdges))
	}
}

func TestGraphStore_GetIncomingEdges(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof1")
	node2.ID = "node-002"
	node3 := NewNode(NodeProof, "proof2")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	edge1 := NewEdge(EdgeProves, "node-002", "node-001")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeProves, "node-003", "node-001")
	edge2.ID = "edge-002"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)

	inEdges := gs.GetIncomingEdges("node-001")
	if len(inEdges) != 2 {
		t.Errorf("expected 2 incoming edges, got %d", len(inEdges))
	}
}

func TestGraphStore_GetNeighbors(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "center")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "neighbor1")
	node2.ID = "node-002"
	node3 := NewNode(NodeLemma, "neighbor2")
	node3.ID = "node-003"
	node4 := NewNode(NodeConcept, "neighbor3")
	node4.ID = "node-004"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)
	gs.AddNode(node4)

	// node2 -> node1 (incoming)
	edge1 := NewEdge(EdgeProves, "node-002", "node-001")
	edge1.ID = "edge-001"
	// node1 -> node3 (outgoing)
	edge2 := NewEdge(EdgeUses, "node-001", "node-003")
	edge2.ID = "edge-002"
	// node1 -> node4 (outgoing)
	edge3 := NewEdge(EdgeDependsOn, "node-001", "node-004")
	edge3.ID = "edge-003"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)
	gs.AddEdge(edge3)

	neighbors := gs.GetNeighbors("node-001")
	if len(neighbors) != 3 {
		t.Errorf("expected 3 neighbors, got %d", len(neighbors))
	}

	// Verify neighbor IDs
	neighborIDs := make(map[string]bool)
	for _, n := range neighbors {
		neighborIDs[n.ID] = true
	}
	if !neighborIDs["node-002"] || !neighborIDs["node-003"] || !neighborIDs["node-004"] {
		t.Error("expected all neighbors to be found")
	}
}

func TestGraphStore_FindNodesByType(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec1")
	node1.ID = "node-001"
	node2 := NewNode(NodeSpec, "spec2")
	node2.ID = "node-002"
	node3 := NewNode(NodeProof, "proof1")
	node3.ID = "node-003"
	node4 := NewNode(NodeLemma, "lemma1")
	node4.ID = "node-004"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)
	gs.AddNode(node4)

	specs := gs.FindNodesByType(NodeSpec)
	if len(specs) != 2 {
		t.Errorf("expected 2 spec nodes, got %d", len(specs))
	}

	proofs := gs.FindNodesByType(NodeProof)
	if len(proofs) != 1 {
		t.Errorf("expected 1 proof node, got %d", len(proofs))
	}

	domains := gs.FindNodesByType(NodeDomain)
	if len(domains) != 0 {
		t.Errorf("expected 0 domain nodes, got %d", len(domains))
	}
}

func TestGraphStore_FindEdgesByType(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"
	node3 := NewNode(NodeLemma, "lemma")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	edge1 := NewEdge(EdgeProves, "node-002", "node-001")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeUses, "node-001", "node-003")
	edge2.ID = "edge-002"
	edge3 := NewEdge(EdgeUses, "node-002", "node-003")
	edge3.ID = "edge-003"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)
	gs.AddEdge(edge3)

	provesEdges := gs.FindEdgesByType(EdgeProves)
	if len(provesEdges) != 1 {
		t.Errorf("expected 1 proves edge, got %d", len(provesEdges))
	}

	usesEdges := gs.FindEdgesByType(EdgeUses)
	if len(usesEdges) != 2 {
		t.Errorf("expected 2 uses edges, got %d", len(usesEdges))
	}
}

func TestGraphStore_FindPath(t *testing.T) {
	gs := NewGraphStore()

	// Create a chain: node1 -> node2 -> node3
	node1 := NewNode(NodeSpec, "start")
	node1.ID = "node-001"
	node2 := NewNode(NodeCandidate, "middle")
	node2.ID = "node-002"
	node3 := NewNode(NodeProof, "end")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	edge1 := NewEdge(EdgeDependsOn, "node-001", "node-002")
	edge1.ID = "edge-001"
	edge1.Weight = 1.0
	edge2 := NewEdge(EdgeDependsOn, "node-002", "node-003")
	edge2.ID = "edge-002"
	edge2.Weight = 1.0
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)

	path := gs.FindPath("node-001", "node-003")
	if path == nil {
		t.Fatal("expected path to be found")
	}
	if len(path.Nodes) != 3 {
		t.Errorf("expected 3 nodes in path, got %d", len(path.Nodes))
	}
	if len(path.Edges) != 2 {
		t.Errorf("expected 2 edges in path, got %d", len(path.Edges))
	}
}

func TestGraphStore_FindPath_NoPath(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "isolated1")
	node1.ID = "node-001"
	node2 := NewNode(NodeSpec, "isolated2")
	node2.ID = "node-002"
	gs.AddNode(node1)
	gs.AddNode(node2)

	path := gs.FindPath("node-001", "node-002")
	if path != nil {
		t.Error("expected no path between disconnected nodes")
	}
}

func TestGraphStore_FindPath_NodeNotFound(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "spec")
	node.ID = "node-001"
	gs.AddNode(node)

	path := gs.FindPath("node-001", "nonexistent")
	if path != nil {
		t.Error("expected nil for non-existent target")
	}

	path = gs.FindPath("nonexistent", "node-001")
	if path != nil {
		t.Error("expected nil for non-existent source")
	}
}

func TestGraphStore_FindPath_SameNode(t *testing.T) {
	gs := NewGraphStore()

	node := NewNode(NodeSpec, "spec")
	node.ID = "node-001"
	gs.AddNode(node)

	path := gs.FindPath("node-001", "node-001")
	if path == nil {
		t.Fatal("expected path to self")
	}
	if len(path.Nodes) != 1 {
		t.Errorf("expected 1 node in path to self, got %d", len(path.Nodes))
	}
}

func TestGraphStore_GetSubgraph(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec1")
	node1.ID = "node-001"
	node2 := NewNode(NodeSpec, "spec2")
	node2.ID = "node-002"
	node3 := NewNode(NodeProof, "proof")
	node3.ID = "node-003"
	node4 := NewNode(NodeLemma, "excluded")
	node4.ID = "node-004"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)
	gs.AddNode(node4)

	edge1 := NewEdge(EdgeSimilarTo, "node-001", "node-002")
	edge1.ID = "edge-001"
	edge2 := NewEdge(EdgeProves, "node-003", "node-001")
	edge2.ID = "edge-002"
	edge3 := NewEdge(EdgeUses, "node-001", "node-004")
	edge3.ID = "edge-003"
	gs.AddEdge(edge1)
	gs.AddEdge(edge2)
	gs.AddEdge(edge3)

	subgraph := gs.GetSubgraph([]string{"node-001", "node-002", "node-003"})

	if len(subgraph.Nodes) != 3 {
		t.Errorf("expected 3 nodes in subgraph, got %d", len(subgraph.Nodes))
	}
	if len(subgraph.Edges) != 2 {
		t.Errorf("expected 2 edges in subgraph (excluding edge to node-004), got %d", len(subgraph.Edges))
	}
}

func TestGraphStore_Stats(t *testing.T) {
	gs := NewGraphStore()

	node1 := NewNode(NodeSpec, "spec1")
	node1.ID = "node-001"
	node2 := NewNode(NodeSpec, "spec2")
	node2.ID = "node-002"
	node3 := NewNode(NodeProof, "proof")
	node3.ID = "node-003"
	gs.AddNode(node1)
	gs.AddNode(node2)
	gs.AddNode(node3)

	edge := NewEdge(EdgeProves, "node-003", "node-001")
	edge.ID = "edge-001"
	gs.AddEdge(edge)

	stats := gs.Stats()

	if stats["total_nodes"] != 3 {
		t.Errorf("expected 3 total nodes, got %v", stats["total_nodes"])
	}
	if stats["total_edges"] != 1 {
		t.Errorf("expected 1 total edge, got %v", stats["total_edges"])
	}

	nodeTypes := stats["node_types"].(map[NodeType]int)
	if nodeTypes[NodeSpec] != 2 {
		t.Errorf("expected 2 spec nodes, got %d", nodeTypes[NodeSpec])
	}
	if nodeTypes[NodeProof] != 1 {
		t.Errorf("expected 1 proof node, got %d", nodeTypes[NodeProof])
	}
}

func TestGraphStore_SaveLoad(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "graph_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	graphPath := filepath.Join(tmpDir, "graph.json")

	// Create and populate graph
	gs := NewGraphStore()
	gs.path = graphPath

	node1 := NewNode(NodeSpec, "spec")
	node1.ID = "node-001"
	specContent := SpecContent{
		State: "Nat",
		Inv:   json.RawMessage(`{"op":"le"}`),
	}
	node1.SetContent(specContent)

	node2 := NewNode(NodeProof, "proof")
	node2.ID = "node-002"

	gs.AddNode(node1)
	gs.AddNode(node2)

	edge := NewEdge(EdgeProves, "node-002", "node-001")
	edge.ID = "edge-001"
	edge.Weight = 0.95
	gs.AddEdge(edge)

	// Save
	err = gs.Save()
	if err != nil {
		t.Fatalf("failed to save graph: %v", err)
	}

	// Create new graph and load
	gs2 := NewGraphStore()
	gs2.path = graphPath
	err = gs2.Load()
	if err != nil {
		t.Fatalf("failed to load graph: %v", err)
	}

	// Verify nodes
	loadedNode := gs2.GetNode("node-001")
	if loadedNode == nil {
		t.Fatal("expected to find loaded node")
	}
	if loadedNode.Name != "spec" {
		t.Errorf("expected name 'spec', got '%s'", loadedNode.Name)
	}

	// Verify content
	var loadedContent SpecContent
	loadedNode.GetContent(&loadedContent)
	if loadedContent.State != "Nat" {
		t.Errorf("expected state 'Nat', got '%s'", loadedContent.State)
	}

	// Verify edges
	loadedEdge := gs2.GetEdge("edge-001")
	if loadedEdge == nil {
		t.Fatal("expected to find loaded edge")
	}
	if loadedEdge.Weight != 0.95 {
		t.Errorf("expected weight 0.95, got %f", loadedEdge.Weight)
	}

	// Verify edge indices were rebuilt
	outEdges := gs2.GetOutgoingEdges("node-002")
	if len(outEdges) != 1 {
		t.Errorf("expected 1 outgoing edge, got %d", len(outEdges))
	}
}

func TestGraphStore_Load_EmptyPath(t *testing.T) {
	gs := NewGraphStore()
	err := gs.Load()
	if err != nil {
		t.Errorf("Load with empty path should return nil, got %v", err)
	}
}

func TestGraphStore_Save_EmptyPath(t *testing.T) {
	gs := NewGraphStore()
	err := gs.Save()
	if err != nil {
		t.Errorf("Save with empty path should return nil, got %v", err)
	}
}

func TestGraphStore_ConcurrentAccess(t *testing.T) {
	gs := NewGraphStore()
	done := make(chan bool, 20)

	// Concurrent adds
	for i := 0; i < 10; i++ {
		go func(n int) {
			node := NewNode(NodeSpec, "concurrent")
			node.ID = time.Now().Format("20060102150405.000000000") + string(rune('a'+n))
			gs.AddNode(node)
			done <- true
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			gs.FindNodesByType(NodeSpec)
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	specs := gs.FindNodesByType(NodeSpec)
	if len(specs) != 10 {
		t.Errorf("expected 10 spec nodes from concurrent writes, got %d", len(specs))
	}
}
