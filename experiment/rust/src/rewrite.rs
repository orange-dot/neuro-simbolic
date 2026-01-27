//! Term rewriting with pattern matching.

use serde::{Deserialize, Serialize};
use serde_json::Value;
use std::collections::HashMap;

/// Pattern for matching expressions
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Pattern(pub Value);

/// Match result with wildcard bindings
#[derive(Debug, Clone)]
pub struct Match {
    pub bindings: HashMap<String, Value>,
}

/// Rewrite rule definition
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RewriteRule {
    pub name: String,
    #[serde(default)]
    pub description: String,
    pub lhs: Value,
    pub rhs: Value,
    #[serde(default)]
    pub priority: i32,
    #[serde(default)]
    pub category: RuleCategory,
    #[serde(default)]
    pub bidirectional: bool,
}

/// Rule category
#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum RuleCategory {
    #[default]
    Simplify,
    Expand,
    Normalize,
    Optimize,
    Semantic,
}

/// Result of a rewrite attempt
#[derive(Debug, Clone)]
pub struct RewriteResult {
    pub success: bool,
    pub rule_name: String,
    pub original: Value,
    pub rewritten: Value,
    pub bindings: HashMap<String, Value>,
    pub depth: usize,
}

/// Collection of rewrite rules
#[derive(Debug, Clone, Default)]
pub struct RuleSet {
    pub name: String,
    pub description: String,
    pub rules: Vec<RewriteRule>,
    pub domain: String,
}

/// Rewrite engine
pub struct Engine {
    rule_sets: Vec<RuleSet>,
}

impl Engine {
    /// Create a new rewrite engine
    pub fn new() -> Self {
        Engine {
            rule_sets: Vec::new(),
        }
    }

    /// Add a rule set
    pub fn add_rule_set(&mut self, rs: RuleSet) {
        self.rule_sets.push(rs);
    }

    /// Match a pattern against an expression
    pub fn match_pattern(&self, pattern: &Value, expr: &Value) -> Option<Match> {
        let mut bindings = HashMap::new();
        if self.match_internal(pattern, expr, &mut bindings) {
            Some(Match { bindings })
        } else {
            None
        }
    }

    fn match_internal(
        &self,
        pattern: &Value,
        expr: &Value,
        bindings: &mut HashMap<String, Value>,
    ) -> bool {
        // Check if pattern is a wildcard string "$x"
        if let Value::String(s) = pattern {
            if let Some(var_name) = s.strip_prefix('$') {
                // Check for consistent binding
                if let Some(existing) = bindings.get(var_name) {
                    return self.values_equal(existing, expr);
                }
                bindings.insert(var_name.to_string(), expr.clone());
                return true;
            }
        }

        match (pattern, expr) {
            (Value::Object(p_map), Value::Object(e_map)) => {
                // Must have same keys
                if p_map.len() != e_map.len() {
                    return false;
                }

                for (key, p_val) in p_map {
                    if let Some(e_val) = e_map.get(key) {
                        if !self.match_value(p_val, e_val, bindings) {
                            return false;
                        }
                    } else {
                        return false;
                    }
                }
                true
            }
            (Value::Array(p_arr), Value::Array(e_arr)) => {
                if p_arr.len() != e_arr.len() {
                    return false;
                }
                for (p, e) in p_arr.iter().zip(e_arr.iter()) {
                    if !self.match_internal(p, e, bindings) {
                        return false;
                    }
                }
                true
            }
            (Value::Number(p), Value::Number(e)) => p == e,
            (Value::String(p), Value::String(e)) => p == e,
            (Value::Bool(p), Value::Bool(e)) => p == e,
            (Value::Null, Value::Null) => true,
            _ => false,
        }
    }

    fn match_value(
        &self,
        p_val: &Value,
        e_val: &Value,
        bindings: &mut HashMap<String, Value>,
    ) -> bool {
        match (p_val, e_val) {
            (Value::Array(p_arr), Value::Array(e_arr)) => {
                if p_arr.len() != e_arr.len() {
                    return false;
                }
                for (p, e) in p_arr.iter().zip(e_arr.iter()) {
                    if !self.match_internal(p, e, bindings) {
                        return false;
                    }
                }
                true
            }
            _ => self.match_internal(p_val, e_val, bindings),
        }
    }

    fn values_equal(&self, a: &Value, b: &Value) -> bool {
        a == b
    }

    /// Substitute bindings into a template
    pub fn substitute(&self, template: &Value, bindings: &HashMap<String, Value>) -> Value {
        // Check if template is a wildcard
        if let Value::String(s) = template {
            if let Some(var_name) = s.strip_prefix('$') {
                if let Some(value) = bindings.get(var_name) {
                    return value.clone();
                }
            }
            return template.clone();
        }

        match template {
            Value::Object(map) => {
                let new_map: serde_json::Map<String, Value> = map
                    .iter()
                    .map(|(k, v)| (k.clone(), self.substitute(v, bindings)))
                    .collect();
                Value::Object(new_map)
            }
            Value::Array(arr) => {
                let new_arr: Vec<Value> = arr
                    .iter()
                    .map(|v| self.substitute(v, bindings))
                    .collect();
                Value::Array(new_arr)
            }
            _ => template.clone(),
        }
    }

    /// Apply a single rewrite rule once
    pub fn rewrite_once(&self, expr: &Value) -> RewriteResult {
        // Try each rule set
        for rs in &self.rule_sets {
            // Sort by priority
            let mut rules: Vec<_> = rs.rules.iter().collect();
            rules.sort_by(|a, b| b.priority.cmp(&a.priority));

            for rule in rules {
                if let Some(result) = self.try_rewrite(expr, rule, 0) {
                    return result;
                }
            }
        }

        RewriteResult {
            success: false,
            rule_name: String::new(),
            original: expr.clone(),
            rewritten: expr.clone(),
            bindings: HashMap::new(),
            depth: 0,
        }
    }

    fn try_rewrite(&self, expr: &Value, rule: &RewriteRule, depth: usize) -> Option<RewriteResult> {
        // Try matching at top level
        if let Some(m) = self.match_pattern(&rule.lhs, expr) {
            let rewritten = self.substitute(&rule.rhs, &m.bindings);
            return Some(RewriteResult {
                success: true,
                rule_name: rule.name.clone(),
                original: expr.clone(),
                rewritten,
                bindings: m.bindings,
                depth,
            });
        }

        // Try matching in subexpressions
        if let Value::Object(map) = expr {
            for (key, val) in map {
                match val {
                    Value::Array(arr) => {
                        for (i, child) in arr.iter().enumerate() {
                            if let Some(mut result) = self.try_rewrite(child, rule, depth + 1) {
                                // Rebuild expression with rewritten child
                                let mut new_arr = arr.clone();
                                new_arr[i] = result.rewritten.clone();
                                let mut new_map = serde_json::Map::new();
                                new_map.insert(key.clone(), Value::Array(new_arr));
                                result.rewritten = Value::Object(new_map);
                                result.original = expr.clone();
                                return Some(result);
                            }
                        }
                    }
                    Value::Object(_) => {
                        if let Some(mut result) = self.try_rewrite(val, rule, depth + 1) {
                            let mut new_map = serde_json::Map::new();
                            new_map.insert(key.clone(), result.rewritten.clone());
                            result.rewritten = Value::Object(new_map);
                            result.original = expr.clone();
                            return Some(result);
                        }
                    }
                    _ => {}
                }
            }
        }

        None
    }
}

impl Default for Engine {
    fn default() -> Self {
        Self::new()
    }
}

impl RuleSet {
    pub fn new(name: &str, description: &str, domain: &str) -> Self {
        RuleSet {
            name: name.to_string(),
            description: description.to_string(),
            rules: Vec::new(),
            domain: domain.to_string(),
        }
    }

    pub fn add(&mut self, rule: RewriteRule) {
        self.rules.push(rule);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_wildcard_match() {
        let engine = Engine::new();
        let pattern: Value = serde_json::json!("$x");
        let expr: Value = serde_json::json!({"nat": 42});

        let m = engine.match_pattern(&pattern, &expr).unwrap();
        assert_eq!(m.bindings.get("x"), Some(&expr));
    }

    #[test]
    fn test_structured_match() {
        let engine = Engine::new();
        let pattern: Value = serde_json::json!({"add": ["$x", {"nat": 0}]});
        let expr: Value = serde_json::json!({"add": [{"var": "s"}, {"nat": 0}]});

        let m = engine.match_pattern(&pattern, &expr).unwrap();
        assert_eq!(
            m.bindings.get("x"),
            Some(&serde_json::json!({"var": "s"}))
        );
    }

    #[test]
    fn test_no_match() {
        let engine = Engine::new();
        let pattern: Value = serde_json::json!({"add": ["$x", {"nat": 0}]});
        let expr: Value = serde_json::json!({"add": [{"var": "s"}, {"nat": 1}]});

        assert!(engine.match_pattern(&pattern, &expr).is_none());
    }

    #[test]
    fn test_consistent_binding() {
        let engine = Engine::new();

        // Same variable must match same expression
        let pattern: Value = serde_json::json!({"add": ["$x", "$x"]});
        let expr_same: Value = serde_json::json!({"add": [{"nat": 1}, {"nat": 1}]});
        let expr_diff: Value = serde_json::json!({"add": [{"nat": 1}, {"nat": 2}]});

        assert!(engine.match_pattern(&pattern, &expr_same).is_some());
        assert!(engine.match_pattern(&pattern, &expr_diff).is_none());
    }

    #[test]
    fn test_substitution() {
        let engine = Engine::new();
        let template: Value = serde_json::json!({"pred": "$x"});
        let mut bindings = HashMap::new();
        bindings.insert("x".to_string(), serde_json::json!({"var": "s"}));

        let result = engine.substitute(&template, &bindings);
        assert_eq!(result, serde_json::json!({"pred": {"var": "s"}}));
    }

    #[test]
    fn test_rewrite_once() {
        let mut engine = Engine::new();

        let mut rs = RuleSet::new("test", "test rules", "nat");
        rs.add(RewriteRule {
            name: "add_zero_right".to_string(),
            description: "x + 0 -> x".to_string(),
            lhs: serde_json::json!({"add": ["$x", {"nat": 0}]}),
            rhs: serde_json::json!("$x"),
            priority: 100,
            category: RuleCategory::Simplify,
            bidirectional: false,
        });
        engine.add_rule_set(rs);

        let expr: Value = serde_json::json!({"add": [{"var": "s"}, {"nat": 0}]});
        let result = engine.rewrite_once(&expr);

        assert!(result.success);
        assert_eq!(result.rule_name, "add_zero_right");
        assert_eq!(result.rewritten, serde_json::json!({"var": "s"}));
    }

    #[test]
    fn test_nested_rewrite() {
        let mut engine = Engine::new();

        let mut rs = RuleSet::new("test", "test rules", "nat");
        rs.add(RewriteRule {
            name: "add_zero_right".to_string(),
            description: "x + 0 -> x".to_string(),
            lhs: serde_json::json!({"add": ["$x", {"nat": 0}]}),
            rhs: serde_json::json!("$x"),
            priority: 100,
            category: RuleCategory::Simplify,
            bidirectional: false,
        });
        engine.add_rule_set(rs);

        // (s + 0) * 2 -> s * 2
        let expr: Value = serde_json::json!({"mul": [{"add": [{"var": "s"}, {"nat": 0}]}, {"nat": 2}]});
        let result = engine.rewrite_once(&expr);

        assert!(result.success);
        assert_eq!(
            result.rewritten,
            serde_json::json!({"mul": [{"var": "s"}, {"nat": 2}]})
        );
    }
}
