//! E-graph implementation for equality saturation.
//!
//! An e-graph efficiently represents equivalence classes of expressions,
//! enabling powerful term rewriting optimizations.

use serde_json::Value;
use std::collections::HashMap;
use std::sync::atomic::{AtomicU64, Ordering};

/// Unique identifier for an equivalence class
pub type ClassId = u64;

/// E-graph: equality graph data structure
pub struct EGraph {
    /// Maps class IDs to their equivalence classes
    classes: HashMap<ClassId, EClass>,
    /// Maps canonical forms to class IDs for deduplication
    hashcons: HashMap<String, ClassId>,
    /// Pending class pairs to merge
    pending: Vec<(ClassId, ClassId)>,
    /// Next available class ID
    next_id: AtomicU64,
    /// Version (increments on structural changes)
    version: u64,
    /// Statistics
    pub stats: EGraphStats,
}

/// An equivalence class of expressions
pub struct EClass {
    /// Unique identifier
    pub id: ClassId,
    /// All nodes in this class
    pub nodes: Vec<ENode>,
    /// Parent nodes that reference this class
    pub parents: Vec<ENode>,
    /// Analysis data
    pub data: AnalysisData,
}

/// A node in the e-graph
#[derive(Clone, Debug)]
pub struct ENode {
    /// Operator (e.g., "add", "mul", "var")
    pub op: String,
    /// Child class IDs (for operators)
    pub children: Vec<ClassId>,
    /// Literal value (for leaves)
    pub value: Option<Value>,
    /// Class this node belongs to
    pub class_id: ClassId,
}

/// Analysis data for an e-class
#[derive(Clone, Default)]
pub struct AnalysisData {
    /// Minimum cost of any expression in this class
    pub cost: f64,
    /// Index of node with minimum cost
    pub best_node_idx: Option<usize>,
}

/// E-graph statistics
#[derive(Clone, Default, Debug)]
pub struct EGraphStats {
    pub num_classes: i64,
    pub num_nodes: i64,
    pub num_merges: i64,
    pub num_rewrites: i64,
    pub iterations: i64,
    pub saturation_hit: bool,
}

impl EGraph {
    /// Create a new empty e-graph
    pub fn new() -> Self {
        EGraph {
            classes: HashMap::new(),
            hashcons: HashMap::new(),
            pending: Vec::new(),
            next_id: AtomicU64::new(1),
            version: 0,
            stats: EGraphStats::default(),
        }
    }

    /// Add an expression to the e-graph, returning its class ID
    pub fn add(&mut self, expr: &Value) -> Result<ClassId, String> {
        self.add_internal(expr)
    }

    fn add_internal(&mut self, expr: &Value) -> Result<ClassId, String> {
        if let Value::Object(map) = expr {
            for (op, value) in map {
                return match op.as_str() {
                    "var" => {
                        let name = value.as_str().ok_or("var value must be string")?;
                        Ok(self.add_var(name))
                    }
                    "nat" => {
                        let n = value.as_i64().ok_or("nat value must be number")?;
                        Ok(self.add_nat(n))
                    }
                    "bool" => {
                        let b = value.as_bool().ok_or("bool value must be boolean")?;
                        Ok(self.add_bool(b))
                    }
                    _ => self.add_op(op, value),
                };
            }
        }
        Err("invalid expression format".to_string())
    }

    fn add_var(&mut self, name: &str) -> ClassId {
        let node = ENode {
            op: "var".to_string(),
            children: vec![],
            value: Some(Value::String(name.to_string())),
            class_id: 0,
        };
        self.add_node(node)
    }

    fn add_nat(&mut self, n: i64) -> ClassId {
        let node = ENode {
            op: "nat".to_string(),
            children: vec![],
            value: Some(Value::Number(n.into())),
            class_id: 0,
        };
        self.add_node(node)
    }

    fn add_bool(&mut self, b: bool) -> ClassId {
        let node = ENode {
            op: "bool".to_string(),
            children: vec![],
            value: Some(Value::Bool(b)),
            class_id: 0,
        };
        self.add_node(node)
    }

    fn add_op(&mut self, op: &str, value: &Value) -> Result<ClassId, String> {
        let mut child_ids = Vec::new();

        match value {
            Value::Array(arr) => {
                for child in arr {
                    let child_id = self.add_internal(child)?;
                    child_ids.push(child_id);
                }
            }
            Value::Object(_) => {
                let child_id = self.add_internal(value)?;
                child_ids.push(child_id);
            }
            _ => return Err("operator value must be array or object".to_string()),
        }

        let node = ENode {
            op: op.to_string(),
            children: child_ids,
            value: None,
            class_id: 0,
        };
        Ok(self.add_node(node))
    }

    fn add_node(&mut self, mut node: ENode) -> ClassId {
        // Compute canonical form
        let canonical = self.canonicalize(&node);

        // Check if already exists
        if let Some(&existing) = self.hashcons.get(&canonical) {
            return existing;
        }

        // Create new class
        let id = self.next_id.fetch_add(1, Ordering::SeqCst);
        node.class_id = id;

        let cost = self.node_cost(&node);
        let class = EClass {
            id,
            nodes: vec![node.clone()],
            parents: vec![],
            data: AnalysisData {
                cost,
                best_node_idx: Some(0),
            },
        };

        // Update parent pointers
        for &child_id in &node.children {
            if let Some(child_class) = self.classes.get_mut(&child_id) {
                child_class.parents.push(node.clone());
            }
        }

        self.classes.insert(id, class);
        self.hashcons.insert(canonical, id);
        self.version += 1;
        self.stats.num_classes += 1;
        self.stats.num_nodes += 1;

        id
    }

    fn canonicalize(&self, node: &ENode) -> String {
        if let Some(ref value) = node.value {
            return serde_json::json!({&node.op: value}).to_string();
        }

        let canonical_children: Vec<ClassId> = node
            .children
            .iter()
            .map(|&c| self.find(c))
            .collect();

        serde_json::json!({
            "op": &node.op,
            "children": canonical_children
        })
        .to_string()
    }

    /// Find the canonical representative of a class (union-find)
    pub fn find(&self, id: ClassId) -> ClassId {
        // Simple implementation without path compression
        id
    }

    /// Merge two equivalence classes
    pub fn merge(&mut self, a: ClassId, b: ClassId) -> ClassId {
        let a = self.find(a);
        let b = self.find(b);

        if a == b {
            return a;
        }

        // Get class sizes to merge smaller into larger
        let (keep, remove) = {
            let class_a = self.classes.get(&a);
            let class_b = self.classes.get(&b);
            match (class_a, class_b) {
                (Some(ca), Some(cb)) => {
                    if ca.nodes.len() >= cb.nodes.len() {
                        (a, b)
                    } else {
                        (b, a)
                    }
                }
                _ => return a,
            }
        };

        // Remove the class to merge
        if let Some(mut removed_class) = self.classes.remove(&remove) {
            if let Some(keep_class) = self.classes.get_mut(&keep) {
                // Move nodes
                for mut node in removed_class.nodes.drain(..) {
                    node.class_id = keep;
                    keep_class.nodes.push(node);
                }

                // Update cost if needed
                if removed_class.data.cost < keep_class.data.cost {
                    keep_class.data.cost = removed_class.data.cost;
                }

                // Move parents
                keep_class.parents.extend(removed_class.parents);

                // Schedule parent rebuilds
                for parent in &keep_class.parents {
                    self.pending.push((parent.class_id, parent.class_id));
                }
            }
        }

        self.version += 1;
        self.stats.num_merges += 1;
        self.stats.num_classes -= 1;

        keep
    }

    /// Rebuild the e-graph after merges
    pub fn rebuild(&mut self) {
        while let Some((a, b)) = self.pending.pop() {
            self.merge(a, b);
        }
        self.rebuild_hashcons();
    }

    fn rebuild_hashcons(&mut self) {
        self.hashcons.clear();
        let class_ids: Vec<ClassId> = self.classes.keys().copied().collect();

        for id in class_ids {
            if let Some(class) = self.classes.get(&id) {
                for node in &class.nodes {
                    let canonical = self.canonicalize(node);
                    if let Some(&existing) = self.hashcons.get(&canonical) {
                        if existing != id {
                            self.pending.push((existing, id));
                        }
                    } else {
                        self.hashcons.insert(canonical, id);
                    }
                }
            }
        }
    }

    fn node_cost(&self, node: &ENode) -> f64 {
        let base_cost = match node.op.as_str() {
            "var" | "nat" | "bool" => 1.0,
            "add" | "sub" => 2.0,
            "mul" => 3.0,
            "div" => 4.0,
            "pred" | "succ" => 1.5,
            "if" => 3.0,
            "eq" | "lt" | "le" | "gt" | "ge" => 2.0,
            "and" | "or" => 1.5,
            "not" => 1.0,
            _ => 2.0,
        };

        let child_cost: f64 = node
            .children
            .iter()
            .filter_map(|&id| self.classes.get(&id))
            .map(|c| c.data.cost)
            .sum();

        base_cost + child_cost
    }

    /// Get a class by ID
    pub fn get_class(&self, id: ClassId) -> Option<&EClass> {
        self.classes.get(&id)
    }

    /// Extract the best expression from a class
    pub fn extract(&self, id: ClassId) -> Option<Value> {
        let class = self.classes.get(&id)?;
        let node = class.data.best_node_idx
            .and_then(|idx| class.nodes.get(idx))
            .or_else(|| class.nodes.first())?;

        self.node_to_json(node)
    }

    fn node_to_json(&self, node: &ENode) -> Option<Value> {
        if let Some(ref value) = node.value {
            return Some(serde_json::json!({&node.op: value}));
        }

        if node.children.len() == 1 {
            let child = self.extract(node.children[0])?;
            return Some(serde_json::json!({&node.op: child}));
        }

        let children: Vec<Value> = node
            .children
            .iter()
            .filter_map(|&id| self.extract(id))
            .collect();

        Some(serde_json::json!({&node.op: children}))
    }

    /// Get the number of classes
    pub fn size(&self) -> usize {
        self.classes.len()
    }

    /// Get total number of nodes
    pub fn total_nodes(&self) -> usize {
        self.classes.values().map(|c| c.nodes.len()).sum()
    }

    /// Get current version
    pub fn version(&self) -> u64 {
        self.version
    }

    /// Get statistics
    pub fn get_stats(&self) -> EGraphStats {
        let mut stats = self.stats.clone();
        stats.num_classes = self.classes.len() as i64;
        stats.num_nodes = self.total_nodes() as i64;
        stats
    }
}

impl Default for EGraph {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_add_and_extract() {
        let mut eg = EGraph::new();
        let expr: Value = serde_json::json!({"pred": {"var": "s"}});

        let id = eg.add(&expr).unwrap();
        assert!(id > 0);

        let extracted = eg.extract(id).unwrap();
        assert_eq!(expr, extracted);
    }

    #[test]
    fn test_add_var() {
        let mut eg = EGraph::new();
        let expr: Value = serde_json::json!({"var": "x"});

        let id = eg.add(&expr).unwrap();
        let extracted = eg.extract(id).unwrap();
        assert_eq!(expr, extracted);
    }

    #[test]
    fn test_add_nat() {
        let mut eg = EGraph::new();
        let expr: Value = serde_json::json!({"nat": 42});

        let id = eg.add(&expr).unwrap();
        let extracted = eg.extract(id).unwrap();
        assert_eq!(expr, extracted);
    }

    #[test]
    fn test_merge() {
        let mut eg = EGraph::new();

        let id1 = eg.add(&serde_json::json!({"nat": 1})).unwrap();
        let id2 = eg.add(&serde_json::json!({"nat": 2})).unwrap();

        assert_ne!(id1, id2);
        let initial_size = eg.size();

        eg.merge(id1, id2);

        assert_eq!(eg.size(), initial_size - 1);
    }

    #[test]
    fn test_hashcons_dedup() {
        let mut eg = EGraph::new();

        let id1 = eg.add(&serde_json::json!({"var": "x"})).unwrap();
        let id2 = eg.add(&serde_json::json!({"var": "x"})).unwrap();

        // Same expression should return same class
        assert_eq!(id1, id2);
    }
}
