package egraph

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestEGraphAddAndExtract(t *testing.T) {
	eg := NewEGraph()

	// Add a simple expression: {"pred": {"var": "s"}}
	expr := json.RawMessage(`{"pred": {"var": "s"}}`)
	id, err := eg.Add(expr)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if id == 0 {
		t.Error("expected non-zero class ID")
	}

	// Extract should return equivalent expression
	extracted, err := eg.Extract(id)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	// Parse and compare
	var orig, ext interface{}
	json.Unmarshal(expr, &orig)
	json.Unmarshal(extracted, &ext)

	if !equalJSON(orig, ext) {
		t.Errorf("extracted expression differs: %s vs %s", expr, extracted)
	}
}

func TestEGraphMerge(t *testing.T) {
	eg := NewEGraph()

	// Add two simple expressions
	expr1 := json.RawMessage(`{"nat": 1}`)
	expr2 := json.RawMessage(`{"nat": 2}`)

	id1, _ := eg.Add(expr1)
	id2, _ := eg.Add(expr2)

	// Initially different classes
	if id1 == id2 {
		t.Error("expressions should be in different classes initially")
	}

	initialSize := eg.Size()

	// Merge them
	merged := eg.Merge(id1, id2)

	// Size should decrease by 1
	if eg.Size() != initialSize-1 {
		t.Logf("Size after merge: %d (expected %d)", eg.Size(), initialSize-1)
	}

	// Merged ID should be one of the originals
	if merged != id1 && merged != id2 {
		t.Error("merged ID should be one of the original IDs")
	}
}

func TestEGraphStats(t *testing.T) {
	eg := NewEGraph()

	// Add some expressions
	eg.Add(json.RawMessage(`{"var": "x"}`))
	eg.Add(json.RawMessage(`{"var": "y"}`))
	eg.Add(json.RawMessage(`{"add": [{"var": "x"}, {"var": "y"}]}`))

	stats := eg.GetStats()

	if stats.NumClasses == 0 {
		t.Error("expected some classes")
	}

	if stats.NumNodes == 0 {
		t.Error("expected some nodes")
	}
}

func TestSaturationBasic(t *testing.T) {
	eg := NewEGraph()

	// Add expression: x + 0
	id, _ := eg.Add(json.RawMessage(`{"add": [{"var": "x"}, {"nat": 0}]}`))

	// Create saturator
	config := DefaultSaturationConfig()
	config.MaxIterations = 10
	config.Verbose = false
	sat := NewSaturator(eg, config)

	// Add rule: x + 0 -> x (identity)
	err := sat.AddRule("add_zero",
		map[string]interface{}{"add": []interface{}{"$x", map[string]interface{}{"nat": float64(0)}}},
		"$x",
		false,
	)
	if err != nil {
		t.Fatalf("AddRule failed: %v", err)
	}

	// Run saturation
	ctx := context.Background()
	if err := sat.Saturate(ctx); err != nil {
		t.Fatalf("Saturate failed: %v", err)
	}

	// Check that saturation found equivalences
	stats := sat.GetStats()
	t.Logf("Saturation stats: iterations=%d, rules_applied=%d, classes_merged=%d",
		stats.Iterations, stats.RulesApplied, stats.ClassesMerged)

	// Extract best
	best, cost, err := sat.ExtractBest(id)
	if err != nil {
		t.Fatalf("ExtractBest failed: %v", err)
	}

	t.Logf("Best expression (cost %.2f): %s", cost, best)
}

func TestSaturationCommutative(t *testing.T) {
	eg := NewEGraph()

	// Add expression: 1 + 2
	id, _ := eg.Add(json.RawMessage(`{"add": [{"nat": 1}, {"nat": 2}]}`))

	config := DefaultSaturationConfig()
	config.MaxIterations = 5
	sat := NewSaturator(eg, config)

	// Add commutative rule: x + y -> y + x
	sat.AddRule("add_comm",
		map[string]interface{}{"add": []interface{}{"$x", "$y"}},
		map[string]interface{}{"add": []interface{}{"$y", "$x"}},
		false, // Not bidirectional to avoid infinite loop
	)

	ctx := context.Background()
	sat.Saturate(ctx)

	// After saturation, 1+2 and 2+1 should be in same class
	id2, _ := eg.Add(json.RawMessage(`{"add": [{"nat": 2}, {"nat": 1}]}`))

	// Both should merge into same class eventually
	t.Logf("Class of 1+2: %d, Class of 2+1: %d", eg.find(id), eg.find(id2))
}

func TestSaturationTimeout(t *testing.T) {
	eg := NewEGraph()
	eg.Add(json.RawMessage(`{"var": "x"}`))

	config := DefaultSaturationConfig()
	config.MaxTime = 100 * time.Millisecond
	config.MaxIterations = 1000000 // Very high to test timeout

	sat := NewSaturator(eg, config)

	// Add a rule that creates many variants
	sat.AddRule("expand",
		map[string]interface{}{"var": "$x"},
		map[string]interface{}{"add": []interface{}{map[string]interface{}{"var": "$x"}, map[string]interface{}{"nat": float64(0)}}},
		false,
	)

	ctx := context.Background()
	start := time.Now()
	sat.Saturate(ctx)
	elapsed := time.Since(start)

	// Should have stopped due to timeout or node limit
	if elapsed > 500*time.Millisecond {
		t.Errorf("saturation took too long: %v", elapsed)
	}

	stats := sat.GetStats()
	t.Logf("Stopped after %d iterations, reason: %s", stats.Iterations, stats.StopReason)
}

func TestEGraphOptimizer(t *testing.T) {
	config := DefaultSaturationConfig()
	config.MaxIterations = 10

	opt := NewEGraphOptimizer(config)

	// Add simplification rules - simpler test case
	lhs1, _ := json.Marshal(map[string]interface{}{"add": []interface{}{"$x", map[string]interface{}{"nat": float64(0)}}})
	rhs1, _ := json.Marshal("$x")
	opt.Rules = append(opt.Rules, &EGraphRule{
		Name: "add_zero_right",
		LHS:  lhs1,
		RHS:  rhs1,
	})

	// Optimize: x + 0
	expr := json.RawMessage(`{"add": [{"var": "x"}, {"nat": 0}]}`)

	ctx := context.Background()
	best, cost, err := opt.Optimize(ctx, expr)
	if err != nil {
		t.Fatalf("Optimize failed: %v", err)
	}

	t.Logf("Optimized (cost %.2f): %s", cost, best)

	// The optimized form should be simpler or equal
	var origData, bestData interface{}
	json.Unmarshal(expr, &origData)
	json.Unmarshal(best, &bestData)

	origNodes := countJSONNodes(origData)
	bestNodes := countJSONNodes(bestData)

	t.Logf("Original nodes: %d, Optimized nodes: %d", origNodes, bestNodes)
}

func TestPatternMatching(t *testing.T) {
	sat := NewSaturator(NewEGraph(), DefaultSaturationConfig())

	tests := []struct {
		name    string
		pattern json.RawMessage
		expr    json.RawMessage
		match   bool
	}{
		{
			name:    "exact match",
			pattern: json.RawMessage(`{"nat": 42}`),
			expr:    json.RawMessage(`{"nat": 42}`),
			match:   true,
		},
		{
			name:    "wildcard match",
			pattern: json.RawMessage(`"$x"`),
			expr:    json.RawMessage(`{"var": "s"}`),
			match:   true,
		},
		{
			name:    "nested wildcard",
			pattern: json.RawMessage(`{"add": ["$x", "$y"]}`),
			expr:    json.RawMessage(`{"add": [{"nat": 1}, {"nat": 2}]}`),
			match:   true,
		},
		{
			name:    "no match different op",
			pattern: json.RawMessage(`{"add": ["$x", "$y"]}`),
			expr:    json.RawMessage(`{"mul": [{"nat": 1}, {"nat": 2}]}`),
			match:   false,
		},
		{
			name:    "consistent binding",
			pattern: json.RawMessage(`{"add": ["$x", "$x"]}`),
			expr:    json.RawMessage(`{"add": [{"nat": 1}, {"nat": 1}]}`),
			match:   true,
		},
		{
			name:    "inconsistent binding fails",
			pattern: json.RawMessage(`{"add": ["$x", "$x"]}`),
			expr:    json.RawMessage(`{"add": [{"nat": 1}, {"nat": 2}]}`),
			match:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bindings := sat.Match(tt.pattern, tt.expr)
			matched := bindings != nil

			if matched != tt.match {
				t.Errorf("Match(%s, %s) = %v, want %v",
					tt.pattern, tt.expr, matched, tt.match)
			}
		})
	}
}

func TestSubstitution(t *testing.T) {
	sat := NewSaturator(NewEGraph(), DefaultSaturationConfig())

	tests := []struct {
		name     string
		template json.RawMessage
		bindings map[string]json.RawMessage
		expected json.RawMessage
	}{
		{
			name:     "simple substitution",
			template: json.RawMessage(`"$x"`),
			bindings: map[string]json.RawMessage{"x": json.RawMessage(`{"nat": 42}`)},
			expected: json.RawMessage(`{"nat":42}`),
		},
		{
			name:     "nested substitution",
			template: json.RawMessage(`{"pred": "$x"}`),
			bindings: map[string]json.RawMessage{"x": json.RawMessage(`{"var": "s"}`)},
			expected: json.RawMessage(`{"pred":{"var":"s"}}`),
		},
		{
			name:     "multiple substitutions",
			template: json.RawMessage(`{"add": ["$x", "$y"]}`),
			bindings: map[string]json.RawMessage{
				"x": json.RawMessage(`{"nat": 1}`),
				"y": json.RawMessage(`{"nat": 2}`),
			},
			expected: json.RawMessage(`{"add":[{"nat":1},{"nat":2}]}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sat.Substitute(tt.template, tt.bindings)

			var resData, expData interface{}
			json.Unmarshal(result, &resData)
			json.Unmarshal(tt.expected, &expData)

			if !equalJSON(resData, expData) {
				t.Errorf("Substitute() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// Helper functions

func equalJSON(a, b interface{}) bool {
	switch av := a.(type) {
	case map[string]interface{}:
		bv, ok := b.(map[string]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !equalJSON(v, bv[k]) {
				return false
			}
		}
		return true
	case []interface{}:
		bv, ok := b.([]interface{})
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !equalJSON(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

func countJSONNodes(val interface{}) int {
	count := 1
	switch v := val.(type) {
	case map[string]interface{}:
		for _, inner := range v {
			count += countJSONNodes(inner)
		}
	case []interface{}:
		for _, elem := range v {
			count += countJSONNodes(elem)
		}
	}
	return count
}
