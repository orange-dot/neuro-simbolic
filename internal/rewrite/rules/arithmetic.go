// Package rules provides predefined rewrite rule sets.
package rules

import (
	"encoding/json"

	"github.com/neurosymbolic/validator/internal/rewrite"
)

// Arithmetic returns the arithmetic rewrite rule set.
func Arithmetic() *rewrite.RuleSet {
	rs := rewrite.NewRuleSet(
		"arithmetic",
		"Rewrite rules for arithmetic expressions over natural numbers",
		"nat",
	)

	// Identity rules
	rs.Add(makeRule("add_zero_right", "x + 0 = x",
		map[string]interface{}{"add": []interface{}{"$x", map[string]interface{}{"nat": 0}}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("add_zero_left", "0 + x = x",
		map[string]interface{}{"add": []interface{}{map[string]interface{}{"nat": 0}, "$x"}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("mul_one_right", "x * 1 = x",
		map[string]interface{}{"mul": []interface{}{"$x", map[string]interface{}{"nat": 1}}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("mul_one_left", "1 * x = x",
		map[string]interface{}{"mul": []interface{}{map[string]interface{}{"nat": 1}, "$x"}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("mul_zero_right", "x * 0 = 0",
		map[string]interface{}{"mul": []interface{}{"$x", map[string]interface{}{"nat": 0}}},
		map[string]interface{}{"nat": 0},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("mul_zero_left", "0 * x = 0",
		map[string]interface{}{"mul": []interface{}{map[string]interface{}{"nat": 0}, "$x"}},
		map[string]interface{}{"nat": 0},
		rewrite.CategorySimplify, 100))

	// Predecessor/Successor rules
	rs.Add(makeRule("pred_succ", "pred(succ(x)) = x",
		map[string]interface{}{"pred": map[string]interface{}{"succ": "$x"}},
		"$x",
		rewrite.CategorySimplify, 90))

	rs.Add(makeRule("succ_pred", "succ(pred(x)) = x (when x > 0)",
		map[string]interface{}{"succ": map[string]interface{}{"pred": "$x"}},
		"$x",
		rewrite.CategorySimplify, 85)) // Lower priority - needs x > 0

	rs.Add(makeRule("pred_zero", "pred(0) = 0",
		map[string]interface{}{"pred": map[string]interface{}{"nat": 0}},
		map[string]interface{}{"nat": 0},
		rewrite.CategorySimplify, 100))

	// Commutativity (for normalization)
	rs.Add(makeRule("add_comm", "x + y = y + x",
		map[string]interface{}{"add": []interface{}{"$x", "$y"}},
		map[string]interface{}{"add": []interface{}{"$y", "$x"}},
		rewrite.CategoryNormalize, 10))

	rs.Add(makeRule("mul_comm", "x * y = y * x",
		map[string]interface{}{"mul": []interface{}{"$x", "$y"}},
		map[string]interface{}{"mul": []interface{}{"$y", "$x"}},
		rewrite.CategoryNormalize, 10))

	// Associativity
	rs.Add(makeRule("add_assoc_left", "(x + y) + z = x + (y + z)",
		map[string]interface{}{"add": []interface{}{
			map[string]interface{}{"add": []interface{}{"$x", "$y"}},
			"$z",
		}},
		map[string]interface{}{"add": []interface{}{
			"$x",
			map[string]interface{}{"add": []interface{}{"$y", "$z"}},
		}},
		rewrite.CategoryNormalize, 20))

	rs.Add(makeRule("mul_assoc_left", "(x * y) * z = x * (y * z)",
		map[string]interface{}{"mul": []interface{}{
			map[string]interface{}{"mul": []interface{}{"$x", "$y"}},
			"$z",
		}},
		map[string]interface{}{"mul": []interface{}{
			"$x",
			map[string]interface{}{"mul": []interface{}{"$y", "$z"}},
		}},
		rewrite.CategoryNormalize, 20))

	// Distributivity
	rs.Add(makeRule("dist_mul_add", "x * (y + z) = x*y + x*z",
		map[string]interface{}{"mul": []interface{}{
			"$x",
			map[string]interface{}{"add": []interface{}{"$y", "$z"}},
		}},
		map[string]interface{}{"add": []interface{}{
			map[string]interface{}{"mul": []interface{}{"$x", "$y"}},
			map[string]interface{}{"mul": []interface{}{"$x", "$z"}},
		}},
		rewrite.CategoryExpand, 30))

	rs.Add(makeRule("factor_common", "x*y + x*z = x * (y + z)",
		map[string]interface{}{"add": []interface{}{
			map[string]interface{}{"mul": []interface{}{"$x", "$y"}},
			map[string]interface{}{"mul": []interface{}{"$x", "$z"}},
		}},
		map[string]interface{}{"mul": []interface{}{
			"$x",
			map[string]interface{}{"add": []interface{}{"$y", "$z"}},
		}},
		rewrite.CategorySimplify, 30))

	// Subtraction identities
	rs.Add(makeRule("sub_zero", "x - 0 = x",
		map[string]interface{}{"sub": []interface{}{"$x", map[string]interface{}{"nat": 0}}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("sub_self", "x - x = 0",
		map[string]interface{}{"sub": []interface{}{"$x", "$x"}},
		map[string]interface{}{"nat": 0},
		rewrite.CategorySimplify, 100))

	// pred as sub 1
	rs.Add(makeRule("pred_to_sub", "pred(x) = x - 1",
		map[string]interface{}{"pred": "$x"},
		map[string]interface{}{"sub": []interface{}{"$x", map[string]interface{}{"nat": 1}}},
		rewrite.CategoryNormalize, 50))

	rs.Add(makeRule("sub_to_pred", "x - 1 = pred(x)",
		map[string]interface{}{"sub": []interface{}{"$x", map[string]interface{}{"nat": 1}}},
		map[string]interface{}{"pred": "$x"},
		rewrite.CategoryNormalize, 50))

	// If-then-else simplifications
	rs.Add(makeRule("if_true", "if true then x else y = x",
		map[string]interface{}{"if": []interface{}{map[string]interface{}{"true": true}, "$x", "$y"}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("if_false", "if false then x else y = y",
		map[string]interface{}{"if": []interface{}{map[string]interface{}{"false": false}, "$x", "$y"}},
		"$y",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("if_same", "if c then x else x = x",
		map[string]interface{}{"if": []interface{}{"$c", "$x", "$x"}},
		"$x",
		rewrite.CategorySimplify, 95))

	// Comparison simplifications
	rs.Add(makeRule("eq_self", "x = x is true",
		map[string]interface{}{"eq": []interface{}{"$x", "$x"}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("le_self", "x <= x is true",
		map[string]interface{}{"le": []interface{}{"$x", "$x"}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("lt_self", "x < x is false",
		map[string]interface{}{"lt": []interface{}{"$x", "$x"}},
		map[string]interface{}{"false": false},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("zero_le_any", "0 <= x is true",
		map[string]interface{}{"le": []interface{}{map[string]interface{}{"nat": 0}, "$x"}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 100))

	// Double negation
	rs.Add(makeRule("not_not", "not(not(x)) = x",
		map[string]interface{}{"not": map[string]interface{}{"not": "$x"}},
		"$x",
		rewrite.CategorySimplify, 100))

	// De Morgan's laws
	rs.Add(makeRule("demorgan_and", "not(x and y) = not(x) or not(y)",
		map[string]interface{}{"not": map[string]interface{}{"and": []interface{}{"$x", "$y"}}},
		map[string]interface{}{"or": []interface{}{
			map[string]interface{}{"not": "$x"},
			map[string]interface{}{"not": "$y"},
		}},
		rewrite.CategoryExpand, 40))

	rs.Add(makeRule("demorgan_or", "not(x or y) = not(x) and not(y)",
		map[string]interface{}{"not": map[string]interface{}{"or": []interface{}{"$x", "$y"}}},
		map[string]interface{}{"and": []interface{}{
			map[string]interface{}{"not": "$x"},
			map[string]interface{}{"not": "$y"},
		}},
		rewrite.CategoryExpand, 40))

	return rs
}

// makeRule creates a rewrite rule from LHS/RHS patterns.
func makeRule(name, desc string, lhs, rhs interface{}, cat rewrite.RuleCategory, priority int) *rewrite.RewriteRule {
	lhsJSON, _ := json.Marshal(lhs)
	rhsJSON, _ := json.Marshal(rhs)

	return &rewrite.RewriteRule{
		Name:        name,
		Description: desc,
		LHS:         rewrite.NewPatternFromJSON(lhsJSON),
		RHS:         rewrite.NewPatternFromJSON(rhsJSON),
		Category:    cat,
		Priority:    priority,
	}
}

// ArithmeticExpansion returns rules that expand arithmetic expressions.
func ArithmeticExpansion() *rewrite.RuleSet {
	rs := rewrite.NewRuleSet(
		"arithmetic_expand",
		"Rules for expanding arithmetic expressions (for exploration)",
		"nat",
	)

	// Expand x to x + 0
	rs.Add(makeRule("expand_add_zero", "x = x + 0",
		"$x",
		map[string]interface{}{"add": []interface{}{"$x", map[string]interface{}{"nat": 0}}},
		rewrite.CategoryExpand, 10))

	// Expand x to x * 1
	rs.Add(makeRule("expand_mul_one", "x = x * 1",
		"$x",
		map[string]interface{}{"mul": []interface{}{"$x", map[string]interface{}{"nat": 1}}},
		rewrite.CategoryExpand, 10))

	// Expand x to succ(pred(x))
	rs.Add(makeRule("expand_succ_pred", "x = succ(pred(x))",
		"$x",
		map[string]interface{}{"succ": map[string]interface{}{"pred": "$x"}},
		rewrite.CategoryExpand, 5))

	return rs
}

// Logic returns rewrite rules for propositional logic.
func Logic() *rewrite.RuleSet {
	rs := rewrite.NewRuleSet(
		"logic",
		"Rewrite rules for propositional logic",
		"prop",
	)

	// Identity and annihilation
	rs.Add(makeRule("and_true_right", "x ∧ true = x",
		map[string]interface{}{"and": []interface{}{"$x", map[string]interface{}{"true": true}}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("and_true_left", "true ∧ x = x",
		map[string]interface{}{"and": []interface{}{map[string]interface{}{"true": true}, "$x"}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("and_false_right", "x ∧ false = false",
		map[string]interface{}{"and": []interface{}{"$x", map[string]interface{}{"false": false}}},
		map[string]interface{}{"false": false},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("and_false_left", "false ∧ x = false",
		map[string]interface{}{"and": []interface{}{map[string]interface{}{"false": false}, "$x"}},
		map[string]interface{}{"false": false},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("or_true_right", "x ∨ true = true",
		map[string]interface{}{"or": []interface{}{"$x", map[string]interface{}{"true": true}}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("or_true_left", "true ∨ x = true",
		map[string]interface{}{"or": []interface{}{map[string]interface{}{"true": true}, "$x"}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("or_false_right", "x ∨ false = x",
		map[string]interface{}{"or": []interface{}{"$x", map[string]interface{}{"false": false}}},
		"$x",
		rewrite.CategorySimplify, 100))

	rs.Add(makeRule("or_false_left", "false ∨ x = x",
		map[string]interface{}{"or": []interface{}{map[string]interface{}{"false": false}, "$x"}},
		"$x",
		rewrite.CategorySimplify, 100))

	// Idempotence
	rs.Add(makeRule("and_idem", "x ∧ x = x",
		map[string]interface{}{"and": []interface{}{"$x", "$x"}},
		"$x",
		rewrite.CategorySimplify, 90))

	rs.Add(makeRule("or_idem", "x ∨ x = x",
		map[string]interface{}{"or": []interface{}{"$x", "$x"}},
		"$x",
		rewrite.CategorySimplify, 90))

	// Complement
	rs.Add(makeRule("and_not", "x ∧ ¬x = false",
		map[string]interface{}{"and": []interface{}{"$x", map[string]interface{}{"not": "$x"}}},
		map[string]interface{}{"false": false},
		rewrite.CategorySimplify, 95))

	rs.Add(makeRule("or_not", "x ∨ ¬x = true",
		map[string]interface{}{"or": []interface{}{"$x", map[string]interface{}{"not": "$x"}}},
		map[string]interface{}{"true": true},
		rewrite.CategorySimplify, 95))

	return rs
}

// AllRules returns all predefined rule sets combined.
func AllRules() []*rewrite.RuleSet {
	return []*rewrite.RuleSet{
		Arithmetic(),
		Logic(),
	}
}
