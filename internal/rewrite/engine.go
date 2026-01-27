// Package rewrite provides term rewriting for automatic candidate generation.
package rewrite

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Engine performs term rewriting using rule sets.
type Engine struct {
	ruleSets  []*RuleSet
	maxDepth  int
	maxRewrites int
	stats     EngineStats
}

// EngineStats tracks rewriting statistics.
type EngineStats struct {
	TotalRewrites    int64
	SuccessfulRewrites int64
	FailedMatches    int64
	MaxDepthReached  int64
}

// NewEngine creates a new rewrite engine.
func NewEngine() *Engine {
	return &Engine{
		ruleSets:    make([]*RuleSet, 0),
		maxDepth:    10,
		maxRewrites: 100,
	}
}

// AddRuleSet adds a rule set to the engine.
func (e *Engine) AddRuleSet(rs *RuleSet) {
	e.ruleSets = append(e.ruleSets, rs)
}

// SetMaxDepth sets the maximum recursion depth for rewriting.
func (e *Engine) SetMaxDepth(d int) {
	e.maxDepth = d
}

// SetMaxRewrites sets the maximum number of rewrites per run.
func (e *Engine) SetMaxRewrites(n int) {
	e.maxRewrites = n
}

// Stats returns the engine statistics.
func (e *Engine) Stats() EngineStats {
	return e.stats
}

// Rewrite applies rules to an expression until no more rules apply.
func (e *Engine) Rewrite(expr json.RawMessage) (json.RawMessage, []RewriteResult, error) {
	var history []RewriteResult
	current := expr
	rewrites := 0

	for rewrites < e.maxRewrites {
		result, err := e.rewriteOnce(current, 0)
		if err != nil {
			return current, history, err
		}
		if !result.Success {
			break
		}

		history = append(history, *result)
		current = result.Rewritten
		rewrites++
		e.stats.SuccessfulRewrites++
	}

	e.stats.TotalRewrites += int64(rewrites)
	return current, history, nil
}

// RewriteOnce applies at most one rewrite rule.
func (e *Engine) RewriteOnce(expr json.RawMessage) (*RewriteResult, error) {
	return e.rewriteOnce(expr, 0)
}

// rewriteOnce tries to apply one rule at any position in the expression.
func (e *Engine) rewriteOnce(expr json.RawMessage, depth int) (*RewriteResult, error) {
	if depth > e.maxDepth {
		e.stats.MaxDepthReached++
		return &RewriteResult{Success: false}, nil
	}

	// Try all rules at the current position
	for _, rs := range e.ruleSets {
		for _, rule := range rs.ByPriority() {
			if match := e.match(rule.LHS, expr); match != nil {
				// Check condition if present
				if rule.Condition != nil {
					if !e.evaluateCondition(*rule.Condition, match) {
						continue
					}
				}

				// Apply the rule
				rewritten, err := e.substitute(rule.RHS, match)
				if err != nil {
					continue
				}

				return &RewriteResult{
					Success:   true,
					RuleName:  rule.Name,
					Original:  expr,
					Rewritten: rewritten,
					Bindings:  match.Bindings,
					Depth:     depth,
				}, nil
			}
		}
	}

	// No rule matched at top level - try subexpressions
	return e.rewriteSubexpressions(expr, depth)
}

// rewriteSubexpressions tries to rewrite within subexpressions.
func (e *Engine) rewriteSubexpressions(expr json.RawMessage, depth int) (*RewriteResult, error) {
	var data interface{}
	if err := json.Unmarshal(expr, &data); err != nil {
		return &RewriteResult{Success: false}, nil
	}

	switch v := data.(type) {
	case map[string]interface{}:
		// Try each value in the map
		for key, val := range v {
			valJSON, _ := json.Marshal(val)
			result, err := e.rewriteOnce(valJSON, depth+1)
			if err != nil {
				return nil, err
			}
			if result.Success {
				// Reconstruct with the rewritten subexpression
				var rewrittenVal interface{}
				json.Unmarshal(result.Rewritten, &rewrittenVal)
				v[key] = rewrittenVal
				newExpr, _ := json.Marshal(v)
				return &RewriteResult{
					Success:   true,
					RuleName:  result.RuleName,
					Original:  expr,
					Rewritten: newExpr,
					Bindings:  result.Bindings,
					Depth:     result.Depth,
				}, nil
			}
		}

	case []interface{}:
		// Try each element in the array
		for i, elem := range v {
			elemJSON, _ := json.Marshal(elem)
			result, err := e.rewriteOnce(elemJSON, depth+1)
			if err != nil {
				return nil, err
			}
			if result.Success {
				// Reconstruct with the rewritten element
				var rewrittenElem interface{}
				json.Unmarshal(result.Rewritten, &rewrittenElem)
				v[i] = rewrittenElem
				newExpr, _ := json.Marshal(v)
				return &RewriteResult{
					Success:   true,
					RuleName:  result.RuleName,
					Original:  expr,
					Rewritten: newExpr,
					Bindings:  result.Bindings,
					Depth:     result.Depth,
				}, nil
			}
		}
	}

	e.stats.FailedMatches++
	return &RewriteResult{Success: false}, nil
}

// match attempts to match a pattern against an expression.
func (e *Engine) match(pattern Pattern, expr json.RawMessage) *Match {
	bindings := make(map[string]json.RawMessage)
	if e.matchRecursive(pattern.Raw(), expr, bindings) {
		return &Match{Bindings: bindings}
	}
	return nil
}

// matchRecursive performs recursive pattern matching.
func (e *Engine) matchRecursive(pattern, expr json.RawMessage, bindings map[string]json.RawMessage) bool {
	// Check for wildcard
	var patternStr string
	if json.Unmarshal(pattern, &patternStr) == nil && strings.HasPrefix(patternStr, "$") {
		name := patternStr[1:]

		// Check for typed wildcard ($x:type)
		if colonIdx := strings.Index(name, ":"); colonIdx > 0 {
			name = name[:colonIdx]
			// Type checking could be added here
		}

		// Check if already bound
		if existing, ok := bindings[name]; ok {
			return string(existing) == string(expr)
		}

		// Bind the wildcard
		bindings[name] = expr
		return true
	}

	// Parse both as generic JSON
	var patternData, exprData interface{}
	if err := json.Unmarshal(pattern, &patternData); err != nil {
		return false
	}
	if err := json.Unmarshal(expr, &exprData); err != nil {
		return false
	}

	return e.matchValues(patternData, exprData, bindings)
}

// matchValues matches two parsed JSON values.
func (e *Engine) matchValues(pattern, expr interface{}, bindings map[string]json.RawMessage) bool {
	switch p := pattern.(type) {
	case string:
		// Check for wildcard in string
		if strings.HasPrefix(p, "$") {
			name := p[1:]
			if colonIdx := strings.Index(name, ":"); colonIdx > 0 {
				name = name[:colonIdx]
			}
			exprJSON, _ := json.Marshal(expr)
			if existing, ok := bindings[name]; ok {
				return string(existing) == string(exprJSON)
			}
			bindings[name] = exprJSON
			return true
		}
		// Literal string match
		es, ok := expr.(string)
		return ok && p == es

	case float64:
		en, ok := expr.(float64)
		return ok && p == en

	case bool:
		eb, ok := expr.(bool)
		return ok && p == eb

	case nil:
		return expr == nil

	case map[string]interface{}:
		em, ok := expr.(map[string]interface{})
		if !ok {
			return false
		}
		// Both must have same keys
		if len(p) != len(em) {
			return false
		}
		for key, pval := range p {
			eval, exists := em[key]
			if !exists {
				return false
			}
			if !e.matchValues(pval, eval, bindings) {
				return false
			}
		}
		return true

	case []interface{}:
		ea, ok := expr.([]interface{})
		if !ok {
			return false
		}
		if len(p) != len(ea) {
			return false
		}
		for i, pval := range p {
			if !e.matchValues(pval, ea[i], bindings) {
				return false
			}
		}
		return true
	}

	return false
}

// substitute applies bindings to a template pattern.
func (e *Engine) substitute(template Pattern, match *Match) (json.RawMessage, error) {
	var data interface{}
	if err := json.Unmarshal(template.Raw(), &data); err != nil {
		return nil, err
	}

	result := e.substituteValue(data, match.Bindings)
	return json.Marshal(result)
}

// substituteValue recursively substitutes bindings in a value.
func (e *Engine) substituteValue(val interface{}, bindings map[string]json.RawMessage) interface{} {
	switch v := val.(type) {
	case string:
		if strings.HasPrefix(v, "$") {
			name := v[1:]
			if colonIdx := strings.Index(name, ":"); colonIdx > 0 {
				name = name[:colonIdx]
			}
			if bound, ok := bindings[name]; ok {
				var result interface{}
				json.Unmarshal(bound, &result)
				return result
			}
		}
		return v

	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, val := range v {
			result[key] = e.substituteValue(val, bindings)
		}
		return result

	case []interface{}:
		result := make([]interface{}, len(v))
		for i, elem := range v {
			result[i] = e.substituteValue(elem, bindings)
		}
		return result

	default:
		return v
	}
}

// evaluateCondition checks if a rule condition is satisfied.
func (e *Engine) evaluateCondition(condition Pattern, match *Match) bool {
	// Substitute bindings into condition
	substCond, err := e.substitute(condition, match)
	if err != nil {
		return false
	}

	// Parse condition
	var cond map[string]interface{}
	if err := json.Unmarshal(substCond, &cond); err != nil {
		return false
	}

	// Simple condition evaluation
	return e.evalCondition(cond)
}

// evalCondition evaluates a simple condition.
func (e *Engine) evalCondition(cond map[string]interface{}) bool {
	// Support basic conditions: eq, ne, gt, lt, ge, le
	for op, args := range cond {
		arr, ok := args.([]interface{})
		if !ok || len(arr) != 2 {
			continue
		}

		left, leftOK := arr[0].(float64)
		right, rightOK := arr[1].(float64)

		if leftOK && rightOK {
			switch op {
			case "eq":
				return left == right
			case "ne":
				return left != right
			case "gt":
				return left > right
			case "lt":
				return left < right
			case "ge":
				return left >= right
			case "le":
				return left <= right
			}
		}
	}

	return true // Default to true for unsupported conditions
}

// GenerateCandidates generates candidate transformations by applying rules.
func (e *Engine) GenerateCandidates(baseTransform json.RawMessage, maxCandidates int) ([]Candidate, error) {
	candidates := make([]Candidate, 0, maxCandidates)
	seen := make(map[string]bool)

	// BFS-style exploration
	queue := []struct {
		expr json.RawMessage
		path []string
	}{{expr: baseTransform, path: nil}}

	for len(queue) > 0 && len(candidates) < maxCandidates {
		current := queue[0]
		queue = queue[1:]

		// Try each rule at each position
		for _, rs := range e.ruleSets {
			for _, rule := range rs.Rules {
				result, err := e.applyRuleAnywhere(current.expr, rule)
				if err != nil || !result.Success {
					continue
				}

				// Check if we've seen this result
				key := string(result.Rewritten)
				if seen[key] {
					continue
				}
				seen[key] = true

				// Create candidate
				path := append(current.path, rule.Name)
				candidate := Candidate{
					Transform:      result.Rewritten,
					DerivationPath: path,
					Score:          e.scoreCandidate(result.Rewritten, path),
					Novelty:        e.computeNovelty(result.Rewritten, candidates),
				}
				candidates = append(candidates, candidate)

				// Add to queue for further exploration
				if len(path) < e.maxDepth {
					queue = append(queue, struct {
						expr json.RawMessage
						path []string
					}{expr: result.Rewritten, path: path})
				}
			}
		}
	}

	return candidates, nil
}

// applyRuleAnywhere tries to apply a rule at any position.
func (e *Engine) applyRuleAnywhere(expr json.RawMessage, rule *RewriteRule) (*RewriteResult, error) {
	// Try at top level
	if match := e.match(rule.LHS, expr); match != nil {
		if rule.Condition == nil || e.evaluateCondition(*rule.Condition, match) {
			rewritten, err := e.substitute(rule.RHS, match)
			if err == nil {
				return &RewriteResult{
					Success:   true,
					RuleName:  rule.Name,
					Original:  expr,
					Rewritten: rewritten,
					Bindings:  match.Bindings,
				}, nil
			}
		}
	}

	// Try subexpressions
	var data interface{}
	if err := json.Unmarshal(expr, &data); err != nil {
		return &RewriteResult{Success: false}, nil
	}

	result, newData := e.applyRuleInValue(data, rule)
	if result != nil && result.Success {
		newExpr, _ := json.Marshal(newData)
		result.Rewritten = newExpr
		result.Original = expr
		return result, nil
	}

	return &RewriteResult{Success: false}, nil
}

// applyRuleInValue tries to apply a rule within a value.
func (e *Engine) applyRuleInValue(val interface{}, rule *RewriteRule) (*RewriteResult, interface{}) {
	switch v := val.(type) {
	case map[string]interface{}:
		for key, inner := range v {
			innerJSON, _ := json.Marshal(inner)
			if match := e.match(rule.LHS, innerJSON); match != nil {
				if rule.Condition == nil || e.evaluateCondition(*rule.Condition, match) {
					rewritten, err := e.substitute(rule.RHS, match)
					if err == nil {
						var newInner interface{}
						json.Unmarshal(rewritten, &newInner)
						newVal := make(map[string]interface{})
						for k, vv := range v {
							if k == key {
								newVal[k] = newInner
							} else {
								newVal[k] = vv
							}
						}
						return &RewriteResult{
							Success:  true,
							RuleName: rule.Name,
							Bindings: match.Bindings,
						}, newVal
					}
				}
			}
			// Recurse
			if result, newInner := e.applyRuleInValue(inner, rule); result != nil && result.Success {
				newVal := make(map[string]interface{})
				for k, vv := range v {
					if k == key {
						newVal[k] = newInner
					} else {
						newVal[k] = vv
					}
				}
				return result, newVal
			}
		}

	case []interface{}:
		for i, elem := range v {
			elemJSON, _ := json.Marshal(elem)
			if match := e.match(rule.LHS, elemJSON); match != nil {
				if rule.Condition == nil || e.evaluateCondition(*rule.Condition, match) {
					rewritten, err := e.substitute(rule.RHS, match)
					if err == nil {
						var newElem interface{}
						json.Unmarshal(rewritten, &newElem)
						newVal := make([]interface{}, len(v))
						copy(newVal, v)
						newVal[i] = newElem
						return &RewriteResult{
							Success:  true,
							RuleName: rule.Name,
							Bindings: match.Bindings,
						}, newVal
					}
				}
			}
			// Recurse
			if result, newElem := e.applyRuleInValue(elem, rule); result != nil && result.Success {
				newVal := make([]interface{}, len(v))
				copy(newVal, v)
				newVal[i] = newElem
				return result, newVal
			}
		}
	}

	return nil, val
}

// scoreCandidate computes a quality score for a candidate.
func (e *Engine) scoreCandidate(expr json.RawMessage, path []string) float64 {
	// Prefer shorter derivation paths
	pathScore := 1.0 / float64(1+len(path))

	// Prefer simpler expressions (fewer nodes)
	var data interface{}
	json.Unmarshal(expr, &data)
	sizeScore := 1.0 / float64(1+countNodes(data))

	return 0.5*pathScore + 0.5*sizeScore
}

// computeNovelty measures how different a candidate is from existing ones.
func (e *Engine) computeNovelty(expr json.RawMessage, existing []Candidate) float64 {
	if len(existing) == 0 {
		return 1.0
	}

	exprStr := string(expr)
	maxSimilarity := 0.0

	for _, c := range existing {
		similarity := stringSimilarity(exprStr, string(c.Transform))
		if similarity > maxSimilarity {
			maxSimilarity = similarity
		}
	}

	return 1.0 - maxSimilarity
}

// countNodes counts the number of nodes in a JSON structure.
func countNodes(val interface{}) int {
	count := 1
	switch v := val.(type) {
	case map[string]interface{}:
		for _, inner := range v {
			count += countNodes(inner)
		}
	case []interface{}:
		for _, elem := range v {
			count += countNodes(elem)
		}
	}
	return count
}

// stringSimilarity computes a simple string similarity metric.
func stringSimilarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	// Simple Jaccard similarity on character bigrams
	bigramsA := make(map[string]bool)
	bigramsB := make(map[string]bool)

	for i := 0; i < len(a)-1; i++ {
		bigramsA[a[i:i+2]] = true
	}
	for i := 0; i < len(b)-1; i++ {
		bigramsB[b[i:i+2]] = true
	}

	intersection := 0
	for bg := range bigramsA {
		if bigramsB[bg] {
			intersection++
		}
	}

	union := len(bigramsA) + len(bigramsB) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// String returns a string representation of a RewriteResult.
func (r RewriteResult) String() string {
	if !r.Success {
		return "no rewrite"
	}
	return fmt.Sprintf("[%s] %s -> %s", r.RuleName, string(r.Original), string(r.Rewritten))
}
