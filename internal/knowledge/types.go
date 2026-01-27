// Package knowledge provides a knowledge graph for proof reuse and semantic retrieval.
package knowledge

import (
	"encoding/json"
	"time"
)

// NodeType identifies the type of knowledge graph node.
type NodeType string

const (
	// NodeSpec represents a specification node.
	NodeSpec NodeType = "spec"
	// NodeCandidate represents a candidate transformation node.
	NodeCandidate NodeType = "candidate"
	// NodeProof represents a proof node.
	NodeProof NodeType = "proof"
	// NodeLemma represents a reusable lemma node.
	NodeLemma NodeType = "lemma"
	// NodeConcept represents an abstract concept.
	NodeConcept NodeType = "concept"
	// NodeDomain represents a mathematical domain.
	NodeDomain NodeType = "domain"
)

// Node represents a node in the knowledge graph.
type Node struct {
	// ID is the unique identifier for this node.
	ID string `json:"id"`

	// Type identifies the kind of node.
	Type NodeType `json:"type"`

	// Name is a human-readable name.
	Name string `json:"name"`

	// Description provides additional context.
	Description string `json:"description,omitempty"`

	// Content is the node's payload (type-specific).
	Content json.RawMessage `json:"content,omitempty"`

	// Metadata holds additional attributes.
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Embedding is a vector representation for semantic search.
	Embedding []float64 `json:"embedding,omitempty"`

	// CreatedAt is when the node was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when the node was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// EdgeType identifies the type of relationship between nodes.
type EdgeType string

const (
	// EdgeProves indicates a proof proves a spec/candidate pair.
	EdgeProves EdgeType = "proves"
	// EdgeDependsOn indicates a dependency relationship.
	EdgeDependsOn EdgeType = "depends_on"
	// EdgeSimilarTo indicates semantic similarity.
	EdgeSimilarTo EdgeType = "similar_to"
	// EdgeGeneralizes indicates a generalization relationship.
	EdgeGeneralizes EdgeType = "generalizes"
	// EdgeSpecializes indicates a specialization relationship.
	EdgeSpecializes EdgeType = "specializes"
	// EdgeUses indicates usage of a lemma or concept.
	EdgeUses EdgeType = "uses"
	// EdgeDerivedFrom indicates derivation (e.g., via rewriting).
	EdgeDerivedFrom EdgeType = "derived_from"
	// EdgeBelongsTo indicates membership in a category/domain.
	EdgeBelongsTo EdgeType = "belongs_to"
)

// Edge represents a directed edge between two nodes.
type Edge struct {
	// ID is the unique identifier for this edge.
	ID string `json:"id"`

	// Type identifies the kind of relationship.
	Type EdgeType `json:"type"`

	// FromID is the source node ID.
	FromID string `json:"from_id"`

	// ToID is the target node ID.
	ToID string `json:"to_id"`

	// Weight is the edge strength/confidence (0.0 to 1.0).
	Weight float64 `json:"weight"`

	// Metadata holds additional attributes.
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// CreatedAt is when the edge was created.
	CreatedAt time.Time `json:"created_at"`
}

// SpecContent holds the content for a Spec node.
type SpecContent struct {
	State  string          `json:"state"`
	Inv    json.RawMessage `json:"inv"`
	Goal   json.RawMessage `json:"goal"`
	Step   json.RawMessage `json:"step"`
	Metric json.RawMessage `json:"metric"`
}

// CandidateContent holds the content for a Candidate node.
type CandidateContent struct {
	Transform      json.RawMessage `json:"transform"`
	DerivationPath []string        `json:"derivation_path,omitempty"`
}

// ProofContent holds the content for a Proof node.
type ProofContent struct {
	Tactics    []string          `json:"tactics"`
	LeanCode   string            `json:"lean_code,omitempty"`
	Success    bool              `json:"success"`
	DurationMs int64             `json:"duration_ms"`
	Metrics    map[string]interface{} `json:"metrics,omitempty"`
}

// LemmaContent holds the content for a Lemma node.
type LemmaContent struct {
	Statement  string   `json:"statement"`
	Proof      string   `json:"proof,omitempty"`
	Parameters []string `json:"parameters,omitempty"`
	Domains    []string `json:"domains,omitempty"`
}

// NewNode creates a new node with default values.
func NewNode(nodeType NodeType, name string) *Node {
	now := time.Now()
	return &Node{
		ID:        generateID(),
		Type:      nodeType,
		Name:      name,
		Metadata:  make(map[string]interface{}),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewEdge creates a new edge between nodes.
func NewEdge(edgeType EdgeType, fromID, toID string) *Edge {
	return &Edge{
		ID:        generateID(),
		Type:      edgeType,
		FromID:    fromID,
		ToID:      toID,
		Weight:    1.0,
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
	}
}

// SetContent sets the node content from a typed struct.
func (n *Node) SetContent(content interface{}) error {
	data, err := json.Marshal(content)
	if err != nil {
		return err
	}
	n.Content = data
	n.UpdatedAt = time.Now()
	return nil
}

// GetContent unmarshals the node content into a typed struct.
func (n *Node) GetContent(target interface{}) error {
	if n.Content == nil {
		return nil
	}
	return json.Unmarshal(n.Content, target)
}

// generateID creates a unique ID based on timestamp.
func generateID() string {
	return time.Now().Format("20060102150405.000000000")
}

// QueryResult represents a search result with relevance score.
type QueryResult struct {
	Node       *Node   `json:"node"`
	Score      float64 `json:"score"`
	MatchReason string `json:"match_reason,omitempty"`
}

// PathResult represents a path between two nodes.
type PathResult struct {
	Nodes []*Node `json:"nodes"`
	Edges []*Edge `json:"edges"`
	Cost  float64 `json:"cost"`
}

// Subgraph represents a subset of the knowledge graph.
type Subgraph struct {
	Nodes []*Node `json:"nodes"`
	Edges []*Edge `json:"edges"`
}
