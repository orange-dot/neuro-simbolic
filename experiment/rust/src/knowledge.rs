//! Knowledge graph for proof reuse and semantic retrieval.
//!
//! Provides a graph-based store for specs, proofs, lemmas, and their relationships.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::time::{SystemTime, UNIX_EPOCH};

/// NodeType identifies the type of knowledge graph node.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum NodeType {
    Spec,
    Candidate,
    Proof,
    Lemma,
    Concept,
    Domain,
}

/// EdgeType identifies the type of relationship between nodes.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum EdgeType {
    Proves,
    DependsOn,
    SimilarTo,
    Generalizes,
    Specializes,
    Uses,
    DerivedFrom,
    BelongsTo,
}

/// Node represents a node in the knowledge graph.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Node {
    pub id: String,
    #[serde(rename = "type")]
    pub node_type: NodeType,
    pub name: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub description: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub content: Option<serde_json::Value>,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub metadata: HashMap<String, serde_json::Value>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub embedding: Vec<f64>,
    pub created_at: String,
    pub updated_at: String,
}

impl Node {
    /// Create a new node with default values.
    pub fn new(node_type: NodeType, name: &str) -> Self {
        let now = generate_timestamp();
        Node {
            id: generate_id(),
            node_type,
            name: name.to_string(),
            description: String::new(),
            content: None,
            metadata: HashMap::new(),
            embedding: Vec::new(),
            created_at: now.clone(),
            updated_at: now,
        }
    }

    /// Set the node content from a value.
    pub fn set_content<T: Serialize>(&mut self, content: &T) -> Result<(), serde_json::Error> {
        self.content = Some(serde_json::to_value(content)?);
        self.updated_at = generate_timestamp();
        Ok(())
    }

    /// Get the node content as a typed value.
    pub fn get_content<T: for<'de> Deserialize<'de>>(&self) -> Option<T> {
        self.content.as_ref().and_then(|c| serde_json::from_value(c.clone()).ok())
    }
}

/// Edge represents a directed edge between two nodes.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Edge {
    pub id: String,
    #[serde(rename = "type")]
    pub edge_type: EdgeType,
    pub from_id: String,
    pub to_id: String,
    pub weight: f64,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub metadata: HashMap<String, serde_json::Value>,
    pub created_at: String,
}

impl Edge {
    /// Create a new edge between nodes.
    pub fn new(edge_type: EdgeType, from_id: &str, to_id: &str) -> Self {
        Edge {
            id: generate_id(),
            edge_type,
            from_id: from_id.to_string(),
            to_id: to_id.to_string(),
            weight: 1.0,
            metadata: HashMap::new(),
            created_at: generate_timestamp(),
        }
    }
}

/// SpecContent holds the content for a Spec node.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct SpecContent {
    pub state: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub inv: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub goal: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub step: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub metric: Option<serde_json::Value>,
}

/// ProofContent holds the content for a Proof node.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct ProofContent {
    pub tactics: Vec<String>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub lean_code: String,
    pub success: bool,
    pub duration_ms: i64,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub metrics: HashMap<String, serde_json::Value>,
}

/// LemmaContent holds the content for a Lemma node.
#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct LemmaContent {
    pub statement: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub proof: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub parameters: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub domains: Vec<String>,
}

/// QueryResult represents a search result with relevance score.
#[derive(Clone, Debug)]
pub struct QueryResult {
    pub node: Node,
    pub score: f64,
    pub match_reason: String,
}

/// GraphStore is an in-memory knowledge graph store.
pub struct GraphStore {
    nodes: HashMap<String, Node>,
    edges: HashMap<String, Edge>,
    outgoing: HashMap<String, Vec<String>>, // node_id -> edge_ids
    incoming: HashMap<String, Vec<String>>, // node_id -> edge_ids
}

impl GraphStore {
    /// Create a new empty graph store.
    pub fn new() -> Self {
        GraphStore {
            nodes: HashMap::new(),
            edges: HashMap::new(),
            outgoing: HashMap::new(),
            incoming: HashMap::new(),
        }
    }

    /// Add a node to the graph.
    pub fn add_node(&mut self, node: Node) -> String {
        let id = node.id.clone();
        self.nodes.insert(id.clone(), node);
        self.outgoing.entry(id.clone()).or_insert_with(Vec::new);
        self.incoming.entry(id.clone()).or_insert_with(Vec::new);
        id
    }

    /// Get a node by ID.
    pub fn get_node(&self, id: &str) -> Option<&Node> {
        self.nodes.get(id)
    }

    /// Get a mutable node by ID.
    pub fn get_node_mut(&mut self, id: &str) -> Option<&mut Node> {
        self.nodes.get_mut(id)
    }

    /// Remove a node and its edges.
    pub fn remove_node(&mut self, id: &str) -> Option<Node> {
        // Remove outgoing edges
        if let Some(edge_ids) = self.outgoing.remove(id) {
            for edge_id in edge_ids {
                if let Some(edge) = self.edges.remove(&edge_id) {
                    if let Some(incoming) = self.incoming.get_mut(&edge.to_id) {
                        incoming.retain(|e| e != &edge_id);
                    }
                }
            }
        }

        // Remove incoming edges
        if let Some(edge_ids) = self.incoming.remove(id) {
            for edge_id in edge_ids {
                if let Some(edge) = self.edges.remove(&edge_id) {
                    if let Some(outgoing) = self.outgoing.get_mut(&edge.from_id) {
                        outgoing.retain(|e| e != &edge_id);
                    }
                }
            }
        }

        self.nodes.remove(id)
    }

    /// Add an edge to the graph.
    pub fn add_edge(&mut self, edge: Edge) -> String {
        let id = edge.id.clone();
        let from_id = edge.from_id.clone();
        let to_id = edge.to_id.clone();

        self.edges.insert(id.clone(), edge);
        self.outgoing.entry(from_id).or_insert_with(Vec::new).push(id.clone());
        self.incoming.entry(to_id).or_insert_with(Vec::new).push(id.clone());

        id
    }

    /// Get an edge by ID.
    pub fn get_edge(&self, id: &str) -> Option<&Edge> {
        self.edges.get(id)
    }

    /// Get outgoing edges from a node.
    pub fn get_outgoing_edges(&self, node_id: &str) -> Vec<&Edge> {
        self.outgoing
            .get(node_id)
            .map(|ids| ids.iter().filter_map(|id| self.edges.get(id)).collect())
            .unwrap_or_default()
    }

    /// Get incoming edges to a node.
    pub fn get_incoming_edges(&self, node_id: &str) -> Vec<&Edge> {
        self.incoming
            .get(node_id)
            .map(|ids| ids.iter().filter_map(|id| self.edges.get(id)).collect())
            .unwrap_or_default()
    }

    /// Get all nodes of a specific type.
    pub fn get_nodes_by_type(&self, node_type: NodeType) -> Vec<&Node> {
        self.nodes.values().filter(|n| n.node_type == node_type).collect()
    }

    /// Get all edges of a specific type.
    pub fn get_edges_by_type(&self, edge_type: EdgeType) -> Vec<&Edge> {
        self.edges.values().filter(|e| e.edge_type == edge_type).collect()
    }

    /// Count total nodes.
    pub fn node_count(&self) -> usize {
        self.nodes.len()
    }

    /// Count total edges.
    pub fn edge_count(&self) -> usize {
        self.edges.len()
    }

    /// Find nodes by name prefix.
    pub fn find_by_name_prefix(&self, prefix: &str) -> Vec<&Node> {
        self.nodes
            .values()
            .filter(|n| n.name.starts_with(prefix))
            .collect()
    }

    /// Find path between two nodes using BFS.
    pub fn find_path(&self, from_id: &str, to_id: &str) -> Option<Vec<String>> {
        if from_id == to_id {
            return Some(vec![from_id.to_string()]);
        }

        let mut visited = std::collections::HashSet::new();
        let mut queue = std::collections::VecDeque::new();
        let mut parent: HashMap<String, String> = HashMap::new();

        queue.push_back(from_id.to_string());
        visited.insert(from_id.to_string());

        while let Some(current) = queue.pop_front() {
            for edge in self.get_outgoing_edges(&current) {
                if !visited.contains(&edge.to_id) {
                    visited.insert(edge.to_id.clone());
                    parent.insert(edge.to_id.clone(), current.clone());

                    if edge.to_id == to_id {
                        // Reconstruct path
                        let mut path = vec![to_id.to_string()];
                        let mut curr = to_id.to_string();
                        while let Some(p) = parent.get(&curr) {
                            path.push(p.clone());
                            curr = p.clone();
                        }
                        path.reverse();
                        return Some(path);
                    }

                    queue.push_back(edge.to_id.clone());
                }
            }
        }

        None
    }
}

impl Default for GraphStore {
    fn default() -> Self {
        Self::new()
    }
}

/// Generate a unique ID based on timestamp.
fn generate_id() -> String {
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default();
    format!("{}.{:09}", now.as_secs(), now.subsec_nanos())
}

/// Generate a timestamp string.
fn generate_timestamp() -> String {
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default();
    format!("{}Z", now.as_secs())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_new_node() {
        let node = Node::new(NodeType::Spec, "countdown");
        assert_eq!(node.node_type, NodeType::Spec);
        assert_eq!(node.name, "countdown");
        assert!(!node.id.is_empty());
    }

    #[test]
    fn test_new_edge() {
        let edge = Edge::new(EdgeType::Proves, "proof1", "spec1");
        assert_eq!(edge.edge_type, EdgeType::Proves);
        assert_eq!(edge.from_id, "proof1");
        assert_eq!(edge.to_id, "spec1");
        assert_eq!(edge.weight, 1.0);
    }

    #[test]
    fn test_graph_add_node() {
        let mut graph = GraphStore::new();
        let node = Node::new(NodeType::Spec, "test");
        let id = graph.add_node(node);

        assert_eq!(graph.node_count(), 1);
        assert!(graph.get_node(&id).is_some());
    }

    #[test]
    fn test_graph_add_edge() {
        let mut graph = GraphStore::new();
        let n1 = graph.add_node(Node::new(NodeType::Proof, "proof1"));
        let n2 = graph.add_node(Node::new(NodeType::Spec, "spec1"));

        let edge = Edge::new(EdgeType::Proves, &n1, &n2);
        let edge_id = graph.add_edge(edge);

        assert_eq!(graph.edge_count(), 1);
        assert!(graph.get_edge(&edge_id).is_some());
    }

    #[test]
    fn test_graph_outgoing_edges() {
        let mut graph = GraphStore::new();
        let n1 = graph.add_node(Node::new(NodeType::Proof, "proof1"));
        let n2 = graph.add_node(Node::new(NodeType::Spec, "spec1"));
        let n3 = graph.add_node(Node::new(NodeType::Spec, "spec2"));

        graph.add_edge(Edge::new(EdgeType::Proves, &n1, &n2));
        graph.add_edge(Edge::new(EdgeType::Proves, &n1, &n3));

        let outgoing = graph.get_outgoing_edges(&n1);
        assert_eq!(outgoing.len(), 2);
    }

    #[test]
    fn test_graph_remove_node() {
        let mut graph = GraphStore::new();
        let n1 = graph.add_node(Node::new(NodeType::Spec, "spec1"));
        let n2 = graph.add_node(Node::new(NodeType::Proof, "proof1"));

        graph.add_edge(Edge::new(EdgeType::Proves, &n2, &n1));

        assert_eq!(graph.node_count(), 2);
        assert_eq!(graph.edge_count(), 1);

        graph.remove_node(&n1);

        assert_eq!(graph.node_count(), 1);
        assert_eq!(graph.edge_count(), 0);
    }

    #[test]
    fn test_graph_find_path() {
        let mut graph = GraphStore::new();
        let n1 = graph.add_node(Node::new(NodeType::Domain, "A"));
        let n2 = graph.add_node(Node::new(NodeType::Domain, "B"));
        let n3 = graph.add_node(Node::new(NodeType::Domain, "C"));

        graph.add_edge(Edge::new(EdgeType::DependsOn, &n1, &n2));
        graph.add_edge(Edge::new(EdgeType::DependsOn, &n2, &n3));

        let path = graph.find_path(&n1, &n3);
        assert!(path.is_some());
        assert_eq!(path.unwrap().len(), 3);
    }

    #[test]
    fn test_graph_no_path() {
        let mut graph = GraphStore::new();
        let n1 = graph.add_node(Node::new(NodeType::Domain, "A"));
        let n2 = graph.add_node(Node::new(NodeType::Domain, "B"));

        let path = graph.find_path(&n1, &n2);
        assert!(path.is_none());
    }

    #[test]
    fn test_node_content() {
        let mut node = Node::new(NodeType::Spec, "test");
        let content = SpecContent {
            state: "Nat".to_string(),
            inv: None,
            goal: None,
            step: None,
            metric: None,
        };

        node.set_content(&content).unwrap();

        let retrieved: Option<SpecContent> = node.get_content();
        assert!(retrieved.is_some());
        assert_eq!(retrieved.unwrap().state, "Nat");
    }

    #[test]
    fn test_get_nodes_by_type() {
        let mut graph = GraphStore::new();
        graph.add_node(Node::new(NodeType::Spec, "spec1"));
        graph.add_node(Node::new(NodeType::Spec, "spec2"));
        graph.add_node(Node::new(NodeType::Proof, "proof1"));

        let specs = graph.get_nodes_by_type(NodeType::Spec);
        assert_eq!(specs.len(), 2);

        let proofs = graph.get_nodes_by_type(NodeType::Proof);
        assert_eq!(proofs.len(), 1);
    }
}
