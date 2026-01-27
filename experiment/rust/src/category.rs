//! Category theory abstractions for domain transfer.
//!
//! Provides functors for mapping specifications and proofs between domains.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// Functor represents a mapping between categories (domains).
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Functor {
    pub name: String,
    pub source_domain: String,
    pub target_domain: String,
    #[serde(default)]
    pub type_map: HashMap<String, String>,
    #[serde(default)]
    pub op_map: HashMap<String, String>,
    #[serde(default)]
    pub preserves: Vec<String>,
    #[serde(default)]
    pub metadata: HashMap<String, serde_json::Value>,
}

impl Functor {
    /// Create a new functor between domains.
    pub fn new(name: &str, source: &str, target: &str) -> Self {
        Functor {
            name: name.to_string(),
            source_domain: source.to_string(),
            target_domain: target.to_string(),
            type_map: HashMap::new(),
            op_map: HashMap::new(),
            preserves: Vec::new(),
            metadata: HashMap::new(),
        }
    }

    /// Add a type mapping.
    pub fn map_type(&mut self, source: &str, target: &str) -> &mut Self {
        self.type_map.insert(source.to_string(), target.to_string());
        self
    }

    /// Add an operation mapping.
    pub fn map_op(&mut self, source: &str, target: &str) -> &mut Self {
        self.op_map.insert(source.to_string(), target.to_string());
        self
    }

    /// Set preserved properties.
    pub fn set_preserves(&mut self, props: Vec<String>) -> &mut Self {
        self.preserves = props;
        self
    }

    /// Validate the functor.
    pub fn validate(&self) -> Result<(), String> {
        if self.name.is_empty() {
            return Err("functor name is required".to_string());
        }
        if self.source_domain.is_empty() {
            return Err("source domain is required".to_string());
        }
        if self.target_domain.is_empty() {
            return Err("target domain is required".to_string());
        }
        Ok(())
    }

    /// Apply the functor to transform an expression.
    pub fn apply(&self, expr: &serde_json::Value) -> serde_json::Value {
        self.transform_value(expr)
    }

    /// Recursively transform a value.
    fn transform_value(&self, val: &serde_json::Value) -> serde_json::Value {
        match val {
            serde_json::Value::Object(map) => self.transform_object(map),
            serde_json::Value::Array(arr) => {
                serde_json::Value::Array(arr.iter().map(|v| self.transform_value(v)).collect())
            }
            serde_json::Value::String(s) => {
                if let Some(mapped) = self.type_map.get(s) {
                    serde_json::Value::String(mapped.clone())
                } else {
                    val.clone()
                }
            }
            _ => val.clone(),
        }
    }

    /// Transform an object (expression node).
    fn transform_object(&self, map: &serde_json::Map<String, serde_json::Value>) -> serde_json::Value {
        let mut result = serde_json::Map::new();

        for (key, val) in map {
            if let Some(mapped_key) = self.op_map.get(key) {
                result.insert(mapped_key.clone(), self.transform_value(val));
            } else {
                result.insert(key.clone(), self.transform_value(val));
            }
        }

        serde_json::Value::Object(result)
    }

    /// Compose this functor with another (self then other).
    pub fn compose(&self, other: &Functor) -> Result<Functor, String> {
        if self.target_domain != other.source_domain {
            return Err(format!(
                "cannot compose: {} -> {} with {} -> {}",
                self.source_domain, self.target_domain,
                other.source_domain, other.target_domain
            ));
        }

        let mut composed = Functor::new(
            &format!("{}_then_{}", self.name, other.name),
            &self.source_domain,
            &other.target_domain,
        );

        // Compose type maps
        for (src, mid) in &self.type_map {
            if let Some(tgt) = other.type_map.get(mid) {
                composed.type_map.insert(src.clone(), tgt.clone());
            } else {
                composed.type_map.insert(src.clone(), mid.clone());
            }
        }

        // Compose operation maps
        for (src, mid) in &self.op_map {
            if let Some(tgt) = other.op_map.get(mid) {
                composed.op_map.insert(src.clone(), tgt.clone());
            } else {
                composed.op_map.insert(src.clone(), mid.clone());
            }
        }

        Ok(composed)
    }
}

/// FunctorRegistry manages a collection of functors.
pub struct FunctorRegistry {
    functors: HashMap<String, Functor>,
    by_route: HashMap<String, HashMap<String, String>>, // source -> target -> functor_name
}

impl FunctorRegistry {
    /// Create a new functor registry.
    pub fn new() -> Self {
        FunctorRegistry {
            functors: HashMap::new(),
            by_route: HashMap::new(),
        }
    }

    /// Register a functor.
    pub fn register(&mut self, functor: Functor) -> Result<(), String> {
        functor.validate()?;

        let name = functor.name.clone();
        let source = functor.source_domain.clone();
        let target = functor.target_domain.clone();

        self.functors.insert(name.clone(), functor);
        self.by_route
            .entry(source)
            .or_insert_with(HashMap::new)
            .insert(target, name);

        Ok(())
    }

    /// Get a functor by name.
    pub fn get(&self, name: &str) -> Option<&Functor> {
        self.functors.get(name)
    }

    /// Find a direct functor from source to target.
    pub fn find_route(&self, source: &str, target: &str) -> Option<&Functor> {
        self.by_route
            .get(source)
            .and_then(|routes| routes.get(target))
            .and_then(|name| self.functors.get(name))
    }

    /// Find a path of functors from source to target using BFS.
    pub fn find_path(&self, source: &str, target: &str) -> Option<Vec<String>> {
        if source == target {
            return Some(Vec::new());
        }

        let mut visited = std::collections::HashSet::new();
        let mut queue = std::collections::VecDeque::new();
        let mut parent: HashMap<String, (String, String)> = HashMap::new(); // domain -> (prev_domain, functor_name)

        queue.push_back(source.to_string());
        visited.insert(source.to_string());

        while let Some(current) = queue.pop_front() {
            if let Some(routes) = self.by_route.get(&current) {
                for (next_domain, functor_name) in routes {
                    if !visited.contains(next_domain) {
                        visited.insert(next_domain.clone());
                        parent.insert(next_domain.clone(), (current.clone(), functor_name.clone()));

                        if next_domain == target {
                            // Reconstruct path
                            let mut path = Vec::new();
                            let mut curr = target.to_string();
                            while let Some((_, f_name)) = parent.get(&curr) {
                                path.push(f_name.clone());
                                if let Some((prev, _)) = parent.get(&curr) {
                                    curr = prev.clone();
                                } else {
                                    break;
                                }
                            }
                            path.reverse();
                            return Some(path);
                        }

                        queue.push_back(next_domain.clone());
                    }
                }
            }
        }

        None
    }

    /// List all registered functor names.
    pub fn list(&self) -> Vec<String> {
        self.functors.keys().cloned().collect()
    }

    /// List all domains.
    pub fn list_domains(&self) -> Vec<String> {
        let mut domains = std::collections::HashSet::new();
        for f in self.functors.values() {
            domains.insert(f.source_domain.clone());
            domains.insert(f.target_domain.clone());
        }
        domains.into_iter().collect()
    }

    /// Get the number of registered functors.
    pub fn functor_count(&self) -> usize {
        self.functors.len()
    }

    /// Get the number of domains.
    pub fn domain_count(&self) -> usize {
        self.list_domains().len()
    }
}

impl Default for FunctorRegistry {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_new_functor() {
        let f = Functor::new("nat_to_int", "Nat", "Int");
        assert_eq!(f.name, "nat_to_int");
        assert_eq!(f.source_domain, "Nat");
        assert_eq!(f.target_domain, "Int");
        assert!(f.type_map.is_empty());
        assert!(f.op_map.is_empty());
    }

    #[test]
    fn test_map_type() {
        let mut f = Functor::new("test", "A", "B");
        f.map_type("TypeA", "TypeB");
        assert_eq!(f.type_map.get("TypeA"), Some(&"TypeB".to_string()));
    }

    #[test]
    fn test_map_op() {
        let mut f = Functor::new("test", "Nat", "Int");
        f.map_op("pred", "sub").map_op("succ", "add");
        assert_eq!(f.op_map.get("pred"), Some(&"sub".to_string()));
        assert_eq!(f.op_map.get("succ"), Some(&"add".to_string()));
    }

    #[test]
    fn test_validate_missing_name() {
        let f = Functor::new("", "A", "B");
        assert!(f.validate().is_err());
    }

    #[test]
    fn test_validate_missing_source() {
        let f = Functor::new("test", "", "B");
        assert!(f.validate().is_err());
    }

    #[test]
    fn test_validate_missing_target() {
        let f = Functor::new("test", "A", "");
        assert!(f.validate().is_err());
    }

    #[test]
    fn test_apply_type_transform() {
        let mut f = Functor::new("test", "A", "B");
        f.type_map.insert("Nat".to_string(), "Int".to_string());

        let input = serde_json::json!("Nat");
        let result = f.apply(&input);
        assert_eq!(result, serde_json::json!("Int"));
    }

    #[test]
    fn test_apply_op_transform() {
        let mut f = Functor::new("nat_to_int", "Nat", "Int");
        f.map_op("pred", "sub").map_op("nat", "int");

        let input = serde_json::json!({"pred": {"nat": 5}});
        let result = f.apply(&input);
        assert_eq!(result, serde_json::json!({"sub": {"int": 5}}));
    }

    #[test]
    fn test_apply_nested_expr() {
        let mut f = Functor::new("nat_to_int", "Nat", "Int");
        f.map_op("add", "add").map_op("nat", "int");

        let input = serde_json::json!({"add": [{"nat": 1}, {"nat": 2}]});
        let result = f.apply(&input);
        assert_eq!(result, serde_json::json!({"add": [{"int": 1}, {"int": 2}]}));
    }

    #[test]
    fn test_compose_functors() {
        let mut f = Functor::new("nat_to_int", "Nat", "Int");
        f.map_type("Nat", "Int").map_op("nat", "int");

        let mut g = Functor::new("int_to_rat", "Int", "Rat");
        g.map_type("Int", "Rat").map_op("int", "rat");

        let composed = f.compose(&g).unwrap();
        assert_eq!(composed.source_domain, "Nat");
        assert_eq!(composed.target_domain, "Rat");
        assert_eq!(composed.type_map.get("Nat"), Some(&"Rat".to_string()));
        assert_eq!(composed.op_map.get("nat"), Some(&"rat".to_string()));
    }

    #[test]
    fn test_compose_incompatible() {
        let f = Functor::new("f", "A", "B");
        let g = Functor::new("g", "C", "D");
        assert!(f.compose(&g).is_err());
    }

    #[test]
    fn test_registry_new() {
        let r = FunctorRegistry::new();
        assert_eq!(r.functor_count(), 0);
        assert_eq!(r.domain_count(), 0);
    }

    #[test]
    fn test_registry_register() {
        let mut r = FunctorRegistry::new();
        let f = Functor::new("nat_to_int", "Nat", "Int");
        r.register(f).unwrap();

        assert_eq!(r.functor_count(), 1);
        assert!(r.get("nat_to_int").is_some());
    }

    #[test]
    fn test_registry_register_invalid() {
        let mut r = FunctorRegistry::new();
        let f = Functor::new("", "A", "B");
        assert!(r.register(f).is_err());
    }

    #[test]
    fn test_registry_find_route() {
        let mut r = FunctorRegistry::new();
        r.register(Functor::new("f1", "A", "B")).unwrap();

        let found = r.find_route("A", "B");
        assert!(found.is_some());
        assert_eq!(found.unwrap().name, "f1");
    }

    #[test]
    fn test_registry_find_route_none() {
        let mut r = FunctorRegistry::new();
        r.register(Functor::new("f1", "A", "B")).unwrap();

        assert!(r.find_route("A", "C").is_none());
    }

    #[test]
    fn test_registry_find_path_multi_hop() {
        let mut r = FunctorRegistry::new();
        r.register(Functor::new("f1", "A", "B")).unwrap();
        r.register(Functor::new("f2", "B", "C")).unwrap();
        r.register(Functor::new("f3", "C", "D")).unwrap();

        let path = r.find_path("A", "D");
        assert!(path.is_some());
        assert_eq!(path.unwrap(), vec!["f1", "f2", "f3"]);
    }

    #[test]
    fn test_registry_find_path_shortest() {
        let mut r = FunctorRegistry::new();
        r.register(Functor::new("direct", "A", "C")).unwrap();
        r.register(Functor::new("f1", "A", "B")).unwrap();
        r.register(Functor::new("f2", "B", "C")).unwrap();

        let path = r.find_path("A", "C");
        assert!(path.is_some());
        assert_eq!(path.unwrap(), vec!["direct"]);
    }

    #[test]
    fn test_registry_list_domains() {
        let mut r = FunctorRegistry::new();
        r.register(Functor::new("f1", "Nat", "Int")).unwrap();
        r.register(Functor::new("f2", "Int", "Rat")).unwrap();

        let domains = r.list_domains();
        assert_eq!(domains.len(), 3);
        assert!(domains.contains(&"Nat".to_string()));
        assert!(domains.contains(&"Int".to_string()));
        assert!(domains.contains(&"Rat".to_string()));
    }
}
