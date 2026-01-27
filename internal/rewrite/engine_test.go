package rewrite

import (
	"encoding/json"
	"testing"
)

func TestPatternMatching(t *testing.T) {
	engine := NewEngine()

	// Test wildcard matching
	pattern := NewPatternFromJSON(json.RawMessage(`"$x"`))
	expr := json.RawMessage(`{"nat": 42}`)

	match := engine.match(pattern, expr)
	if match == nil {
		t.Fatal("expected wildcard to match any expression")
	}

	if string(match.Bindings["x"]) != `{"nat": 42}` {
		t.Errorf("expected binding $x = {nat: 42}, got %s", string(match.Bindings["x"]))
	}
}

func TestStructuredPatternMatching(t *testing.T) {
	engine := NewEngine()

	// Test structured pattern: {"add": ["$x", {"nat": 0}]}
	pattern := NewPatternFromJSON(json.RawMessage(`{"add": ["$x", {"nat": 0}]}`))
	expr := json.RawMessage(`{"add": [{"var": "s"}, {"nat": 0}]}`)

	match := engine.match(pattern, expr)
	if match == nil {
		t.Fatal("expected pattern to match")
	}

	if string(match.Bindings["x"]) != `{"var":"s"}` {
		t.Errorf("expected binding $x = {var: s}, got %s", string(match.Bindings["x"]))
	}
}

func TestPatternNotMatching(t *testing.T) {
	engine := NewEngine()

	// Pattern requires nat 0, expression has nat 1
	pattern := NewPatternFromJSON(json.RawMessage(`{"add": ["$x", {"nat": 0}]}`))
	expr := json.RawMessage(`{"add": [{"var": "s"}, {"nat": 1}]}`)

	match := engine.match(pattern, expr)
	if match != nil {
		t.Fatal("expected pattern not to match")
	}
}

func TestSubstitution(t *testing.T) {
	engine := NewEngine()

	// Template with wildcard
	template := NewPatternFromJSON(json.RawMessage(`"$x"`))
	match := &Match{
		Bindings: map[string]json.RawMessage{
			"x": json.RawMessage(`{"var": "s"}`),
		},
	}

	result, err := engine.substitute(template, match)
	if err != nil {
		t.Fatalf("substitution failed: %v", err)
	}

	if string(result) != `{"var":"s"}` {
		t.Errorf("expected {var: s}, got %s", string(result))
	}
}

func TestRewriteOnce(t *testing.T) {
	engine := NewEngine()

	// Add a simple rule: x + 0 -> x
	rs := NewRuleSet("test", "test rules", "nat")
	lhs := NewPatternFromJSON(json.RawMessage(`{"add": ["$x", {"nat": 0}]}`))
	rhs := NewPatternFromJSON(json.RawMessage(`"$x"`))
	rs.Add(&RewriteRule{
		Name:     "add_zero_right",
		LHS:      lhs,
		RHS:      rhs,
		Priority: 100,
	})
	engine.AddRuleSet(rs)

	// Expression: (s + 0)
	expr := json.RawMessage(`{"add": [{"var": "s"}, {"nat": 0}]}`)

	result, err := engine.RewriteOnce(expr)
	if err != nil {
		t.Fatalf("rewrite failed: %v", err)
	}

	if !result.Success {
		t.Fatal("expected rewrite to succeed")
	}

	if result.RuleName != "add_zero_right" {
		t.Errorf("expected rule add_zero_right, got %s", result.RuleName)
	}

	if string(result.Rewritten) != `{"var":"s"}` {
		t.Errorf("expected {var: s}, got %s", string(result.Rewritten))
	}
}

func TestRewriteNested(t *testing.T) {
	engine := NewEngine()

	// Add rule: x + 0 -> x
	rs := NewRuleSet("test", "test rules", "nat")
	lhs := NewPatternFromJSON(json.RawMessage(`{"add": ["$x", {"nat": 0}]}`))
	rhs := NewPatternFromJSON(json.RawMessage(`"$x"`))
	rs.Add(&RewriteRule{
		Name:     "add_zero_right",
		LHS:      lhs,
		RHS:      rhs,
		Priority: 100,
	})
	engine.AddRuleSet(rs)

	// Nested expression: ((s + 0) * 2)
	expr := json.RawMessage(`{"mul": [{"add": [{"var": "s"}, {"nat": 0}]}, {"nat": 2}]}`)

	result, err := engine.RewriteOnce(expr)
	if err != nil {
		t.Fatalf("rewrite failed: %v", err)
	}

	if !result.Success {
		t.Fatal("expected nested rewrite to succeed")
	}

	// Should rewrite to (s * 2)
	expected := `{"mul":[{"var":"s"},{"nat":2}]}`
	if string(result.Rewritten) != expected {
		t.Errorf("expected %s, got %s", expected, string(result.Rewritten))
	}
}

func TestGenerateCandidates(t *testing.T) {
	engine := NewEngine()

	// Add some expansion rules
	rs := NewRuleSet("expand", "expansion rules", "nat")
	rs.Add(&RewriteRule{
		Name:     "pred_to_sub",
		LHS:      NewPatternFromJSON(json.RawMessage(`{"pred": "$x"}`)),
		RHS:      NewPatternFromJSON(json.RawMessage(`{"sub": ["$x", {"nat": 1}]}`)),
		Priority: 50,
		Category: CategoryNormalize,
	})
	engine.AddRuleSet(rs)

	// Base transform: pred(s)
	base := json.RawMessage(`{"pred": {"var": "s"}}`)

	candidates, err := engine.GenerateCandidates(base, 5)
	if err != nil {
		t.Fatalf("candidate generation failed: %v", err)
	}

	if len(candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}

	// Check that we have diverse candidates
	t.Logf("Generated %d candidates", len(candidates))
	for i, c := range candidates {
		t.Logf("  Candidate %d: %s (score: %.2f, novelty: %.2f)",
			i, string(c.Transform), c.Score, c.Novelty)
	}
}
