//! Intermediate Representation types for the proof system.

use serde::{Deserialize, Serialize};
use serde_json::Value;
use std::fs;
use std::path::Path;

/// Document represents the top-level IR structure.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Document {
    pub spec: Spec,
    pub candidate: Candidate,
    pub proof: Proof,
}

/// Spec defines the specification for a proof problem.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Spec {
    pub name: String,
    pub state: String,
    pub inv: Value,
    pub goal: Value,
    pub step: Value,
    pub metric: Value,
}

/// Candidate defines a candidate implementation.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Candidate {
    pub name: String,
    pub transform: Value,
}

/// Proof defines proof configuration.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Proof {
    pub name: String,
    pub auto: bool,
}

/// Expression type identifier
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ExprType {
    Var,
    Nat,
    Bool,
    Add,
    Sub,
    Mul,
    Div,
    Mod,
    Pow,
    Pred,
    Succ,
    If,
    Eq,
    Ne,
    Lt,
    Le,
    Gt,
    Ge,
    And,
    Or,
    Not,
    Eventually,
    Always,
    Until,
    Unknown,
}

impl ExprType {
    /// Parse expression type from a JSON value
    pub fn from_value(value: &Value) -> Self {
        if let Value::Object(map) = value {
            if let Some(key) = map.keys().next() {
                return match key.as_str() {
                    "var" => ExprType::Var,
                    "nat" => ExprType::Nat,
                    "bool" => ExprType::Bool,
                    "add" => ExprType::Add,
                    "sub" => ExprType::Sub,
                    "mul" => ExprType::Mul,
                    "div" => ExprType::Div,
                    "mod" => ExprType::Mod,
                    "pow" => ExprType::Pow,
                    "pred" => ExprType::Pred,
                    "succ" => ExprType::Succ,
                    "if" => ExprType::If,
                    "eq" => ExprType::Eq,
                    "ne" => ExprType::Ne,
                    "lt" => ExprType::Lt,
                    "le" => ExprType::Le,
                    "gt" => ExprType::Gt,
                    "ge" => ExprType::Ge,
                    "and" => ExprType::And,
                    "or" => ExprType::Or,
                    "not" => ExprType::Not,
                    "eventually" => ExprType::Eventually,
                    "always" => ExprType::Always,
                    "until" => ExprType::Until,
                    _ => ExprType::Unknown,
                };
            }
        }
        ExprType::Unknown
    }
}

/// Extract variable name from a var expression
pub fn as_var(value: &Value) -> Option<&str> {
    value.get("var")?.as_str()
}

/// Extract natural number from a nat expression
pub fn as_nat(value: &Value) -> Option<i64> {
    value.get("nat")?.as_i64()
}

/// Extract boolean from a bool expression
pub fn as_bool(value: &Value) -> Option<bool> {
    value.get("bool")?.as_bool()
}

/// Extract operands from a binary expression
pub fn as_binary(value: &Value) -> Option<(&Value, &Value)> {
    if let Value::Object(map) = value {
        for (_, v) in map {
            if let Value::Array(arr) = v {
                if arr.len() == 2 {
                    return Some((&arr[0], &arr[1]));
                }
            }
        }
    }
    None
}

/// Extract operand from a unary expression
pub fn as_unary(value: &Value) -> Option<&Value> {
    if let Value::Object(map) = value {
        for (_, v) in map {
            return Some(v);
        }
    }
    None
}

impl Document {
    /// Load document from a JSON file
    pub fn load_from_file<P: AsRef<Path>>(path: P) -> Result<Self, String> {
        let content = fs::read_to_string(path)
            .map_err(|e| format!("reading IR file: {}", e))?;
        serde_json::from_str(&content)
            .map_err(|e| format!("parsing IR: {}", e))
    }

    /// Validate the document for basic validity
    pub fn validate(&self) -> Result<(), String> {
        if self.spec.name.is_empty() {
            return Err("spec.name is required".to_string());
        }
        if self.spec.state.is_empty() {
            return Err("spec.state is required".to_string());
        }
        if self.candidate.name.is_empty() {
            return Err("candidate.name is required".to_string());
        }
        if self.proof.name.is_empty() {
            return Err("proof.name is required".to_string());
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_expr_type() {
        let var: Value = serde_json::json!({"var": "x"});
        assert_eq!(ExprType::from_value(&var), ExprType::Var);

        let nat: Value = serde_json::json!({"nat": 42});
        assert_eq!(ExprType::from_value(&nat), ExprType::Nat);

        let add: Value = serde_json::json!({"add": [{"nat": 1}, {"nat": 2}]});
        assert_eq!(ExprType::from_value(&add), ExprType::Add);
    }

    #[test]
    fn test_as_var() {
        let var: Value = serde_json::json!({"var": "x"});
        assert_eq!(as_var(&var), Some("x"));
    }

    #[test]
    fn test_as_nat() {
        let nat: Value = serde_json::json!({"nat": 42});
        assert_eq!(as_nat(&nat), Some(42));
    }
}
