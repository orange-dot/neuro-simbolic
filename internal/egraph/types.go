// Package egraph implements equality graphs for efficient term rewriting.
package egraph

import (
	"encoding/json"
	"sync"
	"sync/atomic"
)

// EGraph represents an equality graph (e-graph) data structure.
// It efficiently represents equivalence classes of expressions.
type EGraph struct {
	mu sync.RWMutex

	// classes maps class IDs to their equivalence classes.
	classes map[ClassID]*EClass

	// hashcons maps canonical forms to class IDs for deduplication.
	hashcons map[string]ClassID

	// parents tracks union-find parent pointers for class IDs.
	parents map[ClassID]ClassID

	// pending contains class pairs waiting to be merged.
	pending []mergePair

	// nextID is the next available class ID.
	nextID uint64

	// version increments on each structural change.
	version uint64

	// Stats tracks e-graph statistics.
	Stats EGraphStats
}

// ClassID uniquely identifies an equivalence class.
type ClassID uint64

// EClass represents an equivalence class of expressions.
type EClass struct {
	// ID is the unique identifier for this class.
	ID ClassID

	// Nodes contains all e-nodes in this class.
	Nodes []*ENode

	// Parents tracks which e-nodes reference this class.
	Parents []*ENode

	// Data holds analysis data for this class.
	Data AnalysisData
}

// ENode represents a node in the e-graph.
// It consists of an operator and child class references.
type ENode struct {
	// Op is the operator (e.g., "add", "mul", "var").
	Op string

	// Children are the child class IDs (for operators).
	Children []ClassID

	// Value holds literal values (for leaves).
	Value interface{}

	// ClassID is the class this node belongs to.
	ClassID ClassID
}

// AnalysisData holds computed data for an e-class.
type AnalysisData struct {
	// Cost is the minimum cost of any expression in this class.
	Cost float64

	// BestNode is the node with minimum cost.
	BestNode *ENode

	// Type is the inferred type (if applicable).
	Type string

	// Properties holds domain-specific analysis results.
	Properties map[string]interface{}
}

// EGraphStats tracks statistics about the e-graph.
type EGraphStats struct {
	NumClasses    int64 `json:"num_classes"`
	NumNodes      int64 `json:"num_nodes"`
	NumMerges     int64 `json:"num_merges"`
	NumRewrites   int64 `json:"num_rewrites"`
	Iterations    int64 `json:"iterations"`
	SaturationHit bool  `json:"saturation_hit"`
}

// mergePair represents two classes to be merged.
type mergePair struct {
	a, b ClassID
}

// NewEGraph creates a new empty e-graph.
func NewEGraph() *EGraph {
	return &EGraph{
		classes:  make(map[ClassID]*EClass),
		hashcons: make(map[string]ClassID),
		parents:  make(map[ClassID]ClassID),
	}
}

// Add adds an expression to the e-graph and returns its class ID.
func (eg *EGraph) Add(expr json.RawMessage) (ClassID, error) {
	eg.mu.Lock()
	defer eg.mu.Unlock()

	return eg.addLocked(expr)
}

// addLocked adds an expression (must hold write lock).
func (eg *EGraph) addLocked(expr json.RawMessage) (ClassID, error) {
	// Parse expression
	var data map[string]interface{}
	if err := json.Unmarshal(expr, &data); err != nil {
		return 0, err
	}

	// Handle different expression types
	for op, value := range data {
		switch op {
		case "var":
			return eg.addVar(value.(string)), nil
		case "nat":
			return eg.addNat(int64(value.(float64))), nil
		case "bool":
			return eg.addBool(value.(bool)), nil
		default:
			// Operator with children
			return eg.addOp(op, value)
		}
	}

	return 0, nil
}

// addVar adds a variable node.
func (eg *EGraph) addVar(name string) ClassID {
	node := &ENode{Op: "var", Value: name}
	return eg.addNode(node)
}

// addNat adds a natural number node.
func (eg *EGraph) addNat(n int64) ClassID {
	node := &ENode{Op: "nat", Value: n}
	return eg.addNode(node)
}

// addBool adds a boolean node.
func (eg *EGraph) addBool(b bool) ClassID {
	node := &ENode{Op: "bool", Value: b}
	return eg.addNode(node)
}

// addOp adds an operator node with children.
func (eg *EGraph) addOp(op string, value interface{}) (ClassID, error) {
	var childIDs []ClassID

	switch v := value.(type) {
	case []interface{}:
		// Binary/n-ary operator
		for _, child := range v {
			childJSON, err := json.Marshal(child)
			if err != nil {
				return 0, err
			}
			childID, err := eg.addLocked(childJSON)
			if err != nil {
				return 0, err
			}
			childIDs = append(childIDs, childID)
		}
	case map[string]interface{}:
		// Unary operator
		childJSON, err := json.Marshal(v)
		if err != nil {
			return 0, err
		}
		childID, err := eg.addLocked(childJSON)
		if err != nil {
			return 0, err
		}
		childIDs = append(childIDs, childID)
	}

	node := &ENode{Op: op, Children: childIDs}
	return eg.addNode(node), nil
}

// addNode adds an e-node, returning existing class if already present.
func (eg *EGraph) addNode(node *ENode) ClassID {
	// Compute canonical form for hashcons
	canonical := eg.canonicalize(node)

	// Check if already exists
	if existing, ok := eg.hashcons[canonical]; ok {
		return existing
	}

	// Create new class
	id := ClassID(atomic.AddUint64(&eg.nextID, 1))
	node.ClassID = id

	class := &EClass{
		ID:    id,
		Nodes: []*ENode{node},
		Data: AnalysisData{
			Cost:       eg.nodeCost(node),
			BestNode:   node,
			Properties: make(map[string]interface{}),
		},
	}

	eg.classes[id] = class
	eg.hashcons[canonical] = id
	eg.parents[id] = id
	eg.version++
	atomic.AddInt64(&eg.Stats.NumClasses, 1)
	atomic.AddInt64(&eg.Stats.NumNodes, 1)

	// Update parent pointers
	for _, childID := range node.Children {
		if child, ok := eg.classes[childID]; ok {
			child.Parents = append(child.Parents, node)
		}
	}

	return id
}

// canonicalize computes a canonical string for an e-node.
func (eg *EGraph) canonicalize(node *ENode) string {
	if node.Value != nil {
		data, _ := json.Marshal(map[string]interface{}{node.Op: node.Value})
		return string(data)
	}

	// Canonicalize children to their representative IDs
	canonicalChildren := make([]ClassID, len(node.Children))
	for i, c := range node.Children {
		canonicalChildren[i] = eg.find(c)
	}

	data, _ := json.Marshal(map[string]interface{}{
		"op":       node.Op,
		"children": canonicalChildren,
	})
	return string(data)
}

// find returns the canonical representative of a class (union-find).
func (eg *EGraph) find(id ClassID) ClassID {
	parent, ok := eg.parents[id]
	if !ok || parent == id {
		return id
	}

	// Follow parent pointers without path compression (safe under read locks).
	for parent != id {
		id = parent
		parent, ok = eg.parents[id]
		if !ok {
			return id
		}
	}
	return id
}

// Merge merges two equivalence classes.
func (eg *EGraph) Merge(a, b ClassID) ClassID {
	eg.mu.Lock()
	defer eg.mu.Unlock()

	return eg.mergeLocked(a, b)
}

// mergeLocked merges classes (must hold write lock).
func (eg *EGraph) mergeLocked(a, b ClassID) ClassID {
	a = eg.find(a)
	b = eg.find(b)

	if a == b {
		return a
	}

	// Merge smaller into larger
	classA := eg.classes[a]
	classB := eg.classes[b]

	if classA == nil || classB == nil {
		return a
	}

	if len(classA.Nodes) < len(classB.Nodes) {
		a, b = b, a
		classA, classB = classB, classA
	}

	// Move all nodes from B to A
	for _, node := range classB.Nodes {
		node.ClassID = a
		classA.Nodes = append(classA.Nodes, node)
	}

	// Update analysis data
	if classB.Data.Cost < classA.Data.Cost {
		classA.Data.Cost = classB.Data.Cost
		classA.Data.BestNode = classB.Data.BestNode
	}

	// Move parents
	classA.Parents = append(classA.Parents, classB.Parents...)

	// Union-find parent pointer
	eg.parents[b] = a

	// Rehash parent nodes to detect new congruences
	for _, parent := range classB.Parents {
		canonical := eg.canonicalize(parent)
		if existing, ok := eg.hashcons[canonical]; ok {
			if existing != parent.ClassID {
				eg.pending = append(eg.pending, mergePair{existing, parent.ClassID})
			}
		} else {
			eg.hashcons[canonical] = parent.ClassID
		}
	}

	// Remove old class
	delete(eg.classes, b)
	eg.version++
	atomic.AddInt64(&eg.Stats.NumMerges, 1)
	atomic.AddInt64(&eg.Stats.NumClasses, -1)

	return a
}

// Rebuild processes pending merges and rebuilds the e-graph.
func (eg *EGraph) Rebuild() {
	eg.mu.Lock()
	defer eg.mu.Unlock()

	for {
		for len(eg.pending) > 0 {
			pair := eg.pending[0]
			eg.pending = eg.pending[1:]
			eg.mergeLocked(pair.a, pair.b)
		}

		// Rebuild hashcons and enqueue any new merges
		eg.rebuildHashcons()
		if len(eg.pending) == 0 {
			break
		}
	}
}

// rebuildHashcons rebuilds the hashcons table.
func (eg *EGraph) rebuildHashcons() {
	eg.hashcons = make(map[string]ClassID)
	for id, class := range eg.classes {
		for _, node := range class.Nodes {
			canonical := eg.canonicalize(node)
			if existing, ok := eg.hashcons[canonical]; ok {
				// Duplicate found, schedule merge
				if existing != id {
					eg.pending = append(eg.pending, mergePair{existing, id})
				}
			} else {
				eg.hashcons[canonical] = id
			}
		}
	}
}

// nodeCost computes the cost of a node.
func (eg *EGraph) nodeCost(node *ENode) float64 {
	// Base costs for different operations
	costs := map[string]float64{
		"var":  1.0,
		"nat":  1.0,
		"bool": 1.0,
		"add":  2.0,
		"sub":  2.0,
		"mul":  3.0,
		"div":  4.0,
		"pred": 1.5,
		"succ": 1.5,
		"if":   3.0,
		"eq":   2.0,
		"lt":   2.0,
		"le":   2.0,
		"gt":   2.0,
		"ge":   2.0,
		"and":  1.5,
		"or":   1.5,
		"not":  1.0,
	}

	cost := costs[node.Op]
	if cost == 0 {
		cost = 2.0 // Default cost
	}

	// Add child costs
	for _, childID := range node.Children {
		if child, ok := eg.classes[childID]; ok {
			cost += child.Data.Cost
		}
	}

	return cost
}

// GetClass returns a class by ID.
func (eg *EGraph) GetClass(id ClassID) *EClass {
	eg.mu.RLock()
	defer eg.mu.RUnlock()
	return eg.classes[id]
}

// Extract extracts the best expression from a class.
func (eg *EGraph) Extract(id ClassID) (json.RawMessage, error) {
	eg.mu.RLock()
	defer eg.mu.RUnlock()

	return eg.extractLocked(id)
}

// extractLocked extracts best expression (must hold read lock).
func (eg *EGraph) extractLocked(id ClassID) (json.RawMessage, error) {
	class := eg.classes[id]
	if class == nil {
		return nil, nil
	}

	node := class.Data.BestNode
	if node == nil && len(class.Nodes) > 0 {
		node = class.Nodes[0]
	}

	return eg.nodeToJSON(node)
}

// nodeToJSON converts an e-node to JSON.
func (eg *EGraph) nodeToJSON(node *ENode) (json.RawMessage, error) {
	if node == nil {
		return nil, nil
	}

	// Leaf node
	if node.Value != nil {
		return json.Marshal(map[string]interface{}{node.Op: node.Value})
	}

	// Operator node
	if len(node.Children) == 1 {
		// Unary operator
		childJSON, err := eg.extractLocked(node.Children[0])
		if err != nil {
			return nil, err
		}
		var child interface{}
		json.Unmarshal(childJSON, &child)
		return json.Marshal(map[string]interface{}{node.Op: child})
	}

	// N-ary operator
	children := make([]interface{}, len(node.Children))
	for i, childID := range node.Children {
		childJSON, err := eg.extractLocked(childID)
		if err != nil {
			return nil, err
		}
		var child interface{}
		json.Unmarshal(childJSON, &child)
		children[i] = child
	}

	return json.Marshal(map[string]interface{}{node.Op: children})
}

// Size returns the number of classes.
func (eg *EGraph) Size() int {
	eg.mu.RLock()
	defer eg.mu.RUnlock()
	return len(eg.classes)
}

// TotalNodes returns the total number of nodes.
func (eg *EGraph) TotalNodes() int {
	eg.mu.RLock()
	defer eg.mu.RUnlock()
	count := 0
	for _, class := range eg.classes {
		count += len(class.Nodes)
	}
	return count
}

// Version returns the current version number.
func (eg *EGraph) Version() uint64 {
	eg.mu.RLock()
	defer eg.mu.RUnlock()
	return eg.version
}

// GetStats returns e-graph statistics.
func (eg *EGraph) GetStats() EGraphStats {
	eg.mu.RLock()
	defer eg.mu.RUnlock()
	stats := eg.Stats
	stats.NumClasses = int64(len(eg.classes))
	count := int64(0)
	for _, class := range eg.classes {
		count += int64(len(class.Nodes))
	}
	stats.NumNodes = count
	return stats
}
