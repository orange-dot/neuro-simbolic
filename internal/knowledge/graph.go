// Package knowledge provides a knowledge graph for proof reuse and semantic retrieval.
package knowledge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// GraphStore manages the knowledge graph.
type GraphStore struct {
	mu       sync.RWMutex
	nodes    map[string]*Node
	edges    map[string]*Edge
	outEdges map[string][]*Edge // nodeID -> outgoing edges
	inEdges  map[string][]*Edge // nodeID -> incoming edges
	path     string             // persistence path
}

// NewGraphStore creates a new knowledge graph store.
func NewGraphStore() *GraphStore {
	return &GraphStore{
		nodes:    make(map[string]*Node),
		edges:    make(map[string]*Edge),
		outEdges: make(map[string][]*Edge),
		inEdges:  make(map[string][]*Edge),
	}
}

// NewPersistentGraphStore creates a graph store with file persistence.
func NewPersistentGraphStore(path string) (*GraphStore, error) {
	gs := NewGraphStore()
	gs.path = path

	// Try to load existing data
	if err := gs.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("loading graph: %w", err)
	}

	return gs, nil
}

// AddNode adds a node to the graph.
func (gs *GraphStore) AddNode(node *Node) error {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if node.ID == "" {
		node.ID = generateID()
	}

	gs.nodes[node.ID] = node
	return nil
}

// GetNode retrieves a node by ID.
func (gs *GraphStore) GetNode(id string) *Node {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.nodes[id]
}

// UpdateNode updates an existing node.
func (gs *GraphStore) UpdateNode(node *Node) error {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if _, exists := gs.nodes[node.ID]; !exists {
		return fmt.Errorf("node not found: %s", node.ID)
	}

	node.UpdatedAt = time.Now()
	gs.nodes[node.ID] = node
	return nil
}

// DeleteNode removes a node and its associated edges.
func (gs *GraphStore) DeleteNode(id string) error {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if _, exists := gs.nodes[id]; !exists {
		return fmt.Errorf("node not found: %s", id)
	}

	// Remove associated edges
	for _, edge := range gs.outEdges[id] {
		delete(gs.edges, edge.ID)
		gs.removeFromInEdges(edge)
	}
	for _, edge := range gs.inEdges[id] {
		delete(gs.edges, edge.ID)
		gs.removeFromOutEdges(edge)
	}

	delete(gs.outEdges, id)
	delete(gs.inEdges, id)
	delete(gs.nodes, id)

	return nil
}

// AddEdge adds an edge to the graph.
func (gs *GraphStore) AddEdge(edge *Edge) error {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	// Verify nodes exist
	if _, exists := gs.nodes[edge.FromID]; !exists {
		return fmt.Errorf("source node not found: %s", edge.FromID)
	}
	if _, exists := gs.nodes[edge.ToID]; !exists {
		return fmt.Errorf("target node not found: %s", edge.ToID)
	}

	if edge.ID == "" {
		edge.ID = generateID()
	}

	gs.edges[edge.ID] = edge
	gs.outEdges[edge.FromID] = append(gs.outEdges[edge.FromID], edge)
	gs.inEdges[edge.ToID] = append(gs.inEdges[edge.ToID], edge)

	return nil
}

// GetEdge retrieves an edge by ID.
func (gs *GraphStore) GetEdge(id string) *Edge {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.edges[id]
}

// DeleteEdge removes an edge.
func (gs *GraphStore) DeleteEdge(id string) error {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	edge, exists := gs.edges[id]
	if !exists {
		return fmt.Errorf("edge not found: %s", id)
	}

	gs.removeFromOutEdges(edge)
	gs.removeFromInEdges(edge)
	delete(gs.edges, id)

	return nil
}

// removeFromOutEdges removes an edge from outEdges index.
func (gs *GraphStore) removeFromOutEdges(edge *Edge) {
	edges := gs.outEdges[edge.FromID]
	for i, e := range edges {
		if e.ID == edge.ID {
			gs.outEdges[edge.FromID] = append(edges[:i], edges[i+1:]...)
			break
		}
	}
}

// removeFromInEdges removes an edge from inEdges index.
func (gs *GraphStore) removeFromInEdges(edge *Edge) {
	edges := gs.inEdges[edge.ToID]
	for i, e := range edges {
		if e.ID == edge.ID {
			gs.inEdges[edge.ToID] = append(edges[:i], edges[i+1:]...)
			break
		}
	}
}

// GetOutgoingEdges returns all outgoing edges from a node.
func (gs *GraphStore) GetOutgoingEdges(nodeID string) []*Edge {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.outEdges[nodeID]
}

// GetIncomingEdges returns all incoming edges to a node.
func (gs *GraphStore) GetIncomingEdges(nodeID string) []*Edge {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.inEdges[nodeID]
}

// GetNeighbors returns all nodes connected to a given node.
func (gs *GraphStore) GetNeighbors(nodeID string) []*Node {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	seen := make(map[string]bool)
	var neighbors []*Node

	for _, edge := range gs.outEdges[nodeID] {
		if !seen[edge.ToID] {
			seen[edge.ToID] = true
			if node := gs.nodes[edge.ToID]; node != nil {
				neighbors = append(neighbors, node)
			}
		}
	}

	for _, edge := range gs.inEdges[nodeID] {
		if !seen[edge.FromID] {
			seen[edge.FromID] = true
			if node := gs.nodes[edge.FromID]; node != nil {
				neighbors = append(neighbors, node)
			}
		}
	}

	return neighbors
}

// FindNodesByType returns all nodes of a given type.
func (gs *GraphStore) FindNodesByType(nodeType NodeType) []*Node {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	var result []*Node
	for _, node := range gs.nodes {
		if node.Type == nodeType {
			result = append(result, node)
		}
	}
	return result
}

// FindEdgesByType returns all edges of a given type.
func (gs *GraphStore) FindEdgesByType(edgeType EdgeType) []*Edge {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	var result []*Edge
	for _, edge := range gs.edges {
		if edge.Type == edgeType {
			result = append(result, edge)
		}
	}
	return result
}

// FindPath finds the shortest path between two nodes.
func (gs *GraphStore) FindPath(fromID, toID string) *PathResult {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	if _, exists := gs.nodes[fromID]; !exists {
		return nil
	}
	if _, exists := gs.nodes[toID]; !exists {
		return nil
	}

	// BFS for shortest path
	type pathState struct {
		nodeID string
		nodes  []*Node
		edges  []*Edge
		cost   float64
	}

	visited := make(map[string]bool)
	queue := []pathState{{
		nodeID: fromID,
		nodes:  []*Node{gs.nodes[fromID]},
		edges:  nil,
		cost:   0,
	}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.nodeID == toID {
			return &PathResult{
				Nodes: current.nodes,
				Edges: current.edges,
				Cost:  current.cost,
			}
		}

		if visited[current.nodeID] {
			continue
		}
		visited[current.nodeID] = true

		for _, edge := range gs.outEdges[current.nodeID] {
			if !visited[edge.ToID] {
				newNodes := make([]*Node, len(current.nodes)+1)
				copy(newNodes, current.nodes)
				newNodes[len(current.nodes)] = gs.nodes[edge.ToID]

				newEdges := make([]*Edge, len(current.edges)+1)
				copy(newEdges, current.edges)
				newEdges[len(current.edges)] = edge

				queue = append(queue, pathState{
					nodeID: edge.ToID,
					nodes:  newNodes,
					edges:  newEdges,
					cost:   current.cost + (1.0 - edge.Weight),
				})
			}
		}
	}

	return nil
}

// GetSubgraph extracts a subgraph containing specified nodes and their connections.
func (gs *GraphStore) GetSubgraph(nodeIDs []string) *Subgraph {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	nodeSet := make(map[string]bool)
	for _, id := range nodeIDs {
		nodeSet[id] = true
	}

	var nodes []*Node
	var edges []*Edge

	for _, id := range nodeIDs {
		if node := gs.nodes[id]; node != nil {
			nodes = append(nodes, node)
		}
	}

	for _, edge := range gs.edges {
		if nodeSet[edge.FromID] && nodeSet[edge.ToID] {
			edges = append(edges, edge)
		}
	}

	return &Subgraph{Nodes: nodes, Edges: edges}
}

// Stats returns statistics about the graph.
func (gs *GraphStore) Stats() map[string]interface{} {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	nodeTypeCount := make(map[NodeType]int)
	for _, node := range gs.nodes {
		nodeTypeCount[node.Type]++
	}

	edgeTypeCount := make(map[EdgeType]int)
	for _, edge := range gs.edges {
		edgeTypeCount[edge.Type]++
	}

	return map[string]interface{}{
		"total_nodes":     len(gs.nodes),
		"total_edges":     len(gs.edges),
		"node_types":      nodeTypeCount,
		"edge_types":      edgeTypeCount,
	}
}

// persistedGraph represents the JSON structure for persistence.
type persistedGraph struct {
	Nodes []*Node `json:"nodes"`
	Edges []*Edge `json:"edges"`
}

// Save persists the graph to disk.
func (gs *GraphStore) Save() error {
	if gs.path == "" {
		return nil
	}

	gs.mu.RLock()
	defer gs.mu.RUnlock()

	nodes := make([]*Node, 0, len(gs.nodes))
	for _, node := range gs.nodes {
		nodes = append(nodes, node)
	}

	edges := make([]*Edge, 0, len(gs.edges))
	for _, edge := range gs.edges {
		edges = append(edges, edge)
	}

	data, err := json.MarshalIndent(persistedGraph{
		Nodes: nodes,
		Edges: edges,
	}, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(gs.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmpPath := gs.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, gs.path)
}

// Load restores the graph from disk.
func (gs *GraphStore) Load() error {
	if gs.path == "" {
		return nil
	}

	data, err := os.ReadFile(gs.path)
	if err != nil {
		return err
	}

	var pg persistedGraph
	if err := json.Unmarshal(data, &pg); err != nil {
		return err
	}

	gs.mu.Lock()
	defer gs.mu.Unlock()

	gs.nodes = make(map[string]*Node)
	gs.edges = make(map[string]*Edge)
	gs.outEdges = make(map[string][]*Edge)
	gs.inEdges = make(map[string][]*Edge)

	for _, node := range pg.Nodes {
		gs.nodes[node.ID] = node
	}

	for _, edge := range pg.Edges {
		gs.edges[edge.ID] = edge
		gs.outEdges[edge.FromID] = append(gs.outEdges[edge.FromID], edge)
		gs.inEdges[edge.ToID] = append(gs.inEdges[edge.ToID], edge)
	}

	return nil
}
