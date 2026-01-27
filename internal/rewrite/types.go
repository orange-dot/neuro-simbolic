// Package rewrite provides term rewriting for automatic candidate generation.
package rewrite

import (
	"encoding/json"
	"fmt"
)

// Pattern represents a pattern for matching IR expressions.
// Patterns can contain:
// - Literal values (nat, bool, var names)
// - Wildcards ($x, $y, etc.) that match any expression
// - Typed wildcards ($n:nat, $p:prop) that match expressions of specific types
type Pattern struct {
	raw json.RawMessage
}

// Match represents a successful pattern match with bindings.
type Match struct {
	// Bindings maps wildcard names to matched expressions.
	Bindings map[string]json.RawMessage
}

// RewriteRule defines a single rewrite rule.
type RewriteRule struct {
	// Name is a unique identifier for this rule.
	Name string `json:"name"`

	// Description explains what this rule does.
	Description string `json:"description"`

	// LHS is the pattern to match (left-hand side).
	LHS Pattern `json:"lhs"`

	// RHS is the replacement template (right-hand side).
	RHS Pattern `json:"rhs"`

	// Condition is an optional guard that must be satisfied.
	// Uses the same expression syntax as IR.
	Condition *Pattern `json:"condition,omitempty"`

	// Priority determines rule application order (higher = earlier).
	Priority int `json:"priority"`

	// Category classifies the rule type.
	Category RuleCategory `json:"category"`

	// Bidirectional indicates if the rule can be applied in reverse.
	Bidirectional bool `json:"bidirectional"`

	// Metadata holds additional information.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// RuleCategory classifies rewrite rules.
type RuleCategory string

const (
	// CategorySimplify reduces expression complexity.
	CategorySimplify RuleCategory = "simplify"
	// CategoryExpand increases expression complexity (for exploration).
	CategoryExpand RuleCategory = "expand"
	// CategoryNormalize converts to canonical form.
	CategoryNormalize RuleCategory = "normalize"
	// CategoryOptimize improves efficiency.
	CategoryOptimize RuleCategory = "optimize"
	// CategorySemantic preserves semantics but changes structure.
	CategorySemantic RuleCategory = "semantic"
)

// RuleSet is a collection of rewrite rules.
type RuleSet struct {
	// Name identifies this rule set.
	Name string `json:"name"`

	// Description explains the purpose of this rule set.
	Description string `json:"description"`

	// Rules are the rewrite rules in this set.
	Rules []*RewriteRule `json:"rules"`

	// Domain specifies what this rule set applies to.
	Domain string `json:"domain"`
}

// NewRuleSet creates an empty rule set.
func NewRuleSet(name, description, domain string) *RuleSet {
	return &RuleSet{
		Name:        name,
		Description: description,
		Domain:      domain,
		Rules:       make([]*RewriteRule, 0),
	}
}

// Add adds a rule to the set.
func (rs *RuleSet) Add(rule *RewriteRule) {
	rs.Rules = append(rs.Rules, rule)
}

// ByCategory returns rules of a specific category.
func (rs *RuleSet) ByCategory(cat RuleCategory) []*RewriteRule {
	var result []*RewriteRule
	for _, r := range rs.Rules {
		if r.Category == cat {
			result = append(result, r)
		}
	}
	return result
}

// ByPriority returns rules sorted by priority (highest first).
func (rs *RuleSet) ByPriority() []*RewriteRule {
	result := make([]*RewriteRule, len(rs.Rules))
	copy(result, rs.Rules)

	// Simple bubble sort (rules are typically small sets)
	for i := 0; i < len(result)-1; i++ {
		for j := 0; j < len(result)-i-1; j++ {
			if result[j].Priority < result[j+1].Priority {
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}
	return result
}

// RewriteResult represents the outcome of a rewrite attempt.
type RewriteResult struct {
	// Success indicates if any rewrite was applied.
	Success bool

	// RuleName is the name of the applied rule.
	RuleName string

	// Original is the original expression.
	Original json.RawMessage

	// Rewritten is the result after rewriting.
	Rewritten json.RawMessage

	// Bindings are the matched wildcard bindings.
	Bindings map[string]json.RawMessage

	// Depth is the recursion depth at which the rewrite occurred.
	Depth int
}

// Candidate represents a generated candidate transformation.
type Candidate struct {
	// Transform is the candidate transformation expression.
	Transform json.RawMessage `json:"transform"`

	// DerivationPath shows which rules were applied.
	DerivationPath []string `json:"derivation_path"`

	// Score is a heuristic quality score.
	Score float64 `json:"score"`

	// Novelty indicates how different this is from previous candidates.
	Novelty float64 `json:"novelty"`
}

// UnmarshalJSON implements JSON unmarshaling for Pattern.
func (p *Pattern) UnmarshalJSON(data []byte) error {
	p.raw = make(json.RawMessage, len(data))
	copy(p.raw, data)
	return nil
}

// MarshalJSON implements JSON marshaling for Pattern.
func (p Pattern) MarshalJSON() ([]byte, error) {
	if p.raw == nil {
		return []byte("null"), nil
	}
	return p.raw, nil
}

// Raw returns the raw JSON of the pattern.
func (p Pattern) Raw() json.RawMessage {
	return p.raw
}

// IsWildcard checks if this pattern is a wildcard (starts with $).
func (p Pattern) IsWildcard() (string, bool) {
	var s string
	if err := json.Unmarshal(p.raw, &s); err != nil {
		return "", false
	}
	if len(s) > 0 && s[0] == '$' {
		return s[1:], true
	}
	return "", false
}

// String returns a string representation of the pattern.
func (p Pattern) String() string {
	return string(p.raw)
}

// NewPattern creates a pattern from a JSON value.
func NewPattern(v interface{}) (Pattern, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return Pattern{}, fmt.Errorf("marshaling pattern: %w", err)
	}
	return Pattern{raw: data}, nil
}

// NewPatternFromJSON creates a pattern from raw JSON.
func NewPatternFromJSON(data json.RawMessage) Pattern {
	return Pattern{raw: data}
}
