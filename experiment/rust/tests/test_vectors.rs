//! Test runner using shared JSON test vectors

use neuro_symbolic::{egraph, rewrite};
use serde::Deserialize;
use serde_json::Value;
use std::collections::HashMap;
use std::fs;
use std::path::Path;

/// Test case for add/extract operations
#[derive(Debug, Deserialize)]
struct AddExtractTest {
    name: String,
    input: Value,
    expected: Value,
}

#[derive(Debug, Deserialize)]
struct AddExtractSuite {
    name: String,
    tests: Vec<AddExtractTest>,
}

/// Test case for pattern matching
#[derive(Debug, Deserialize)]
struct PatternMatchTest {
    name: String,
    pattern: Value,
    expr: Value,
    should_match: bool,
    #[serde(default)]
    bindings: HashMap<String, Value>,
}

#[derive(Debug, Deserialize)]
struct PatternMatchSuite {
    name: String,
    tests: Vec<PatternMatchTest>,
}

/// Test case for substitution
#[derive(Debug, Deserialize)]
struct SubstitutionTest {
    name: String,
    template: Value,
    bindings: HashMap<String, Value>,
    expected: Value,
}

#[derive(Debug, Deserialize)]
struct SubstitutionSuite {
    name: String,
    tests: Vec<SubstitutionTest>,
}

/// Test case for rewrite rules
#[derive(Debug, Deserialize)]
struct RewriteRuleTest {
    name: String,
    rule: RewriteRuleDef,
    input: Value,
    expected: Value,
    should_apply: bool,
}

#[derive(Debug, Deserialize)]
struct RewriteRuleDef {
    name: String,
    lhs: Value,
    rhs: Value,
}

#[derive(Debug, Deserialize)]
struct RewriteRuleSuite {
    name: String,
    tests: Vec<RewriteRuleTest>,
}

fn test_vectors_path() -> std::path::PathBuf {
    let manifest_dir = env!("CARGO_MANIFEST_DIR");
    Path::new(manifest_dir).join("..").join("test_vectors")
}

#[test]
fn test_egraph_add_extract() {
    let path = test_vectors_path().join("egraph").join("add_extract.json");
    let content = fs::read_to_string(&path)
        .expect(&format!("Failed to read {:?}", path));
    let suite: AddExtractSuite = serde_json::from_str(&content)
        .expect("Failed to parse test suite");

    println!("Running {} tests from {}", suite.tests.len(), suite.name);

    for test in &suite.tests {
        let mut eg = egraph::EGraph::new();
        let id = eg.add(&test.input).expect(&format!("Failed to add in test: {}", test.name));
        let extracted = eg.extract(id).expect(&format!("Failed to extract in test: {}", test.name));

        assert_eq!(
            extracted, test.expected,
            "Test '{}' failed: extracted {:?} != expected {:?}",
            test.name, extracted, test.expected
        );
        println!("  PASS: {}", test.name);
    }
}

#[test]
fn test_pattern_matching() {
    let path = test_vectors_path().join("rewrite").join("pattern_match.json");
    let content = fs::read_to_string(&path)
        .expect(&format!("Failed to read {:?}", path));
    let suite: PatternMatchSuite = serde_json::from_str(&content)
        .expect("Failed to parse test suite");

    println!("Running {} tests from {}", suite.tests.len(), suite.name);

    let engine = rewrite::Engine::new();

    for test in &suite.tests {
        let result = engine.match_pattern(&test.pattern, &test.expr);

        if test.should_match {
            assert!(
                result.is_some(),
                "Test '{}' should match but didn't",
                test.name
            );

            let m = result.unwrap();
            for (name, expected_value) in &test.bindings {
                let actual = m.bindings.get(name);
                assert!(
                    actual.is_some(),
                    "Test '{}': missing binding for ${}",
                    test.name, name
                );
                assert_eq!(
                    actual.unwrap(), expected_value,
                    "Test '{}': binding ${} differs",
                    test.name, name
                );
            }
        } else {
            assert!(
                result.is_none(),
                "Test '{}' should not match but did",
                test.name
            );
        }
        println!("  PASS: {}", test.name);
    }
}

#[test]
fn test_substitution() {
    let path = test_vectors_path().join("rewrite").join("substitution.json");
    let content = fs::read_to_string(&path)
        .expect(&format!("Failed to read {:?}", path));
    let suite: SubstitutionSuite = serde_json::from_str(&content)
        .expect("Failed to parse test suite");

    println!("Running {} tests from {}", suite.tests.len(), suite.name);

    let engine = rewrite::Engine::new();

    for test in &suite.tests {
        let result = engine.substitute(&test.template, &test.bindings);

        assert_eq!(
            result, test.expected,
            "Test '{}' failed: result {:?} != expected {:?}",
            test.name, result, test.expected
        );
        println!("  PASS: {}", test.name);
    }
}

#[test]
fn test_rewrite_rules() {
    let path = test_vectors_path().join("rewrite").join("rewrite_rules.json");
    let content = fs::read_to_string(&path)
        .expect(&format!("Failed to read {:?}", path));
    let suite: RewriteRuleSuite = serde_json::from_str(&content)
        .expect("Failed to parse test suite");

    println!("Running {} tests from {}", suite.tests.len(), suite.name);

    for test in &suite.tests {
        let mut engine = rewrite::Engine::new();

        let mut rs = rewrite::RuleSet::new("test", "test rules", "nat");
        rs.add(rewrite::RewriteRule {
            name: test.rule.name.clone(),
            description: String::new(),
            lhs: test.rule.lhs.clone(),
            rhs: test.rule.rhs.clone(),
            priority: 100,
            category: rewrite::RuleCategory::Simplify,
            bidirectional: false,
        });
        engine.add_rule_set(rs);

        let result = engine.rewrite_once(&test.input);

        if test.should_apply {
            assert!(
                result.success,
                "Test '{}': rule should apply but didn't",
                test.name
            );
            assert_eq!(
                result.rewritten, test.expected,
                "Test '{}' failed: rewritten {:?} != expected {:?}",
                test.name, result.rewritten, test.expected
            );
        } else {
            assert!(
                !result.success,
                "Test '{}': rule should not apply but did",
                test.name
            );
        }
        println!("  PASS: {}", test.name);
    }
}
