// Package egraph implements equality saturation for term rewriting.
package egraph

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// EGraphRule represents a rewrite rule for e-graph saturation.
type EGraphRule struct {
	// Name is a unique identifier for this rule.
	Name string

	// LHS is the left-hand side pattern.
	LHS json.RawMessage

	// RHS is the right-hand side template.
	RHS json.RawMessage

	// Bidirectional indicates if the rule can be applied in reverse.
	Bidirectional bool
}

// Saturator performs equality saturation on an e-graph.
type Saturator struct {
	// EGraph to saturate.
	EGraph *EGraph

	// Rules to apply during saturation.
	Rules []*EGraphRule

	// Config for saturation behavior.
	Config SaturationConfig

	// Stats tracks saturation statistics.
	Stats SaturationStats
}

// SaturationConfig configures the saturation process.
type SaturationConfig struct {
	// MaxIterations limits saturation iterations.
	MaxIterations int

	// MaxNodes limits e-graph size.
	MaxNodes int

	// MaxTime limits saturation time.
	MaxTime time.Duration

	// Timeout per iteration.
	IterationTimeout time.Duration

	// EnableCostGuided uses cost to prioritize rewrites.
	EnableCostGuided bool

	// CostThreshold stops when best cost is below this.
	CostThreshold float64

	// Verbose enables detailed logging.
	Verbose bool
}

// DefaultSaturationConfig returns default configuration.
func DefaultSaturationConfig() SaturationConfig {
	return SaturationConfig{
		MaxIterations:    30,
		MaxNodes:         10000,
		MaxTime:          30 * time.Second,
		IterationTimeout: 5 * time.Second,
		EnableCostGuided: true,
		CostThreshold:    0,
		Verbose:          false,
	}
}

// SaturationStats tracks saturation statistics.
type SaturationStats struct {
	Iterations     int           `json:"iterations"`
	RulesApplied   int           `json:"rules_applied"`
	ClassesMerged  int           `json:"classes_merged"`
	NodesAdded     int           `json:"nodes_added"`
	TotalTime      time.Duration `json:"total_time"`
	Saturated      bool          `json:"saturated"`
	StopReason     string        `json:"stop_reason"`
	InitialClasses int           `json:"initial_classes"`
	FinalClasses   int           `json:"final_classes"`
}

// NewSaturator creates a new saturator.
func NewSaturator(eg *EGraph, config SaturationConfig) *Saturator {
	return &Saturator{
		EGraph: eg,
		Config: config,
	}
}

// AddRules adds rewrite rules to the saturator.
func (s *Saturator) AddRules(rules ...*EGraphRule) {
	s.Rules = append(s.Rules, rules...)
}

// AddRule adds a single rewrite rule.
func (s *Saturator) AddRule(name string, lhs, rhs interface{}, bidirectional bool) error {
	lhsJSON, err := json.Marshal(lhs)
	if err != nil {
		return err
	}
	rhsJSON, err := json.Marshal(rhs)
	if err != nil {
		return err
	}

	rule := &EGraphRule{
		Name:          name,
		LHS:           lhsJSON,
		RHS:           rhsJSON,
		Bidirectional: bidirectional,
	}
	s.Rules = append(s.Rules, rule)

	// If bidirectional, add reverse rule
	if bidirectional {
		reverse := &EGraphRule{
			Name: name + "_rev",
			LHS:  rhsJSON,
			RHS:  lhsJSON,
		}
		s.Rules = append(s.Rules, reverse)
	}

	return nil
}

// Saturate runs equality saturation until a fixpoint or limit is reached.
func (s *Saturator) Saturate(ctx context.Context) error {
	startTime := time.Now()
	s.Stats = SaturationStats{
		InitialClasses: s.EGraph.Size(),
	}

	// Apply timeout
	if s.Config.MaxTime > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.Config.MaxTime)
		defer cancel()
	}

	for i := 0; i < s.Config.MaxIterations; i++ {
		select {
		case <-ctx.Done():
			s.Stats.StopReason = "timeout"
			s.Stats.TotalTime = time.Since(startTime)
			s.Stats.FinalClasses = s.EGraph.Size()
			return ctx.Err()
		default:
		}

		s.Stats.Iterations = i + 1

		// Check node limit
		if s.EGraph.TotalNodes() >= s.Config.MaxNodes {
			s.Stats.StopReason = "max_nodes"
			break
		}

		// Apply all rules
		changed := s.applyRules(ctx)

		// Rebuild e-graph
		s.EGraph.Rebuild()

		s.log("Iteration %d: %d classes, %d nodes, changed=%v",
			i+1, s.EGraph.Size(), s.EGraph.TotalNodes(), changed)

		// Check for saturation
		if !changed {
			s.Stats.Saturated = true
			s.Stats.StopReason = "saturated"
			break
		}

		// Check cost threshold
		if s.Config.EnableCostGuided && s.Config.CostThreshold > 0 {
			// Check if best cost is below threshold
			// (would need to track root class)
		}
	}

	if s.Stats.StopReason == "" {
		s.Stats.StopReason = "max_iterations"
	}

	s.Stats.TotalTime = time.Since(startTime)
	s.Stats.FinalClasses = s.EGraph.Size()

	return nil
}

// applyRules applies all rewrite rules once.
func (s *Saturator) applyRules(ctx context.Context) bool {
	changed := false

	// Collect all classes to process
	s.EGraph.mu.RLock()
	classIDs := make([]ClassID, 0, len(s.EGraph.classes))
	for id := range s.EGraph.classes {
		classIDs = append(classIDs, id)
	}
	s.EGraph.mu.RUnlock()

	// Apply rules to each class
	for _, classID := range classIDs {
		select {
		case <-ctx.Done():
			return changed
		default:
		}

		// Extract current expression from class
		expr, err := s.EGraph.Extract(classID)
		if err != nil || expr == nil {
			continue
		}

		// Try each rule
		for _, rule := range s.Rules {
			if s.applyRule(classID, expr, rule) {
				changed = true
				s.Stats.RulesApplied++
			}
		}
	}

	return changed
}

// applyRule tries to apply a single rule to a class.
func (s *Saturator) applyRule(classID ClassID, expr json.RawMessage, rule *EGraphRule) bool {
	// Try to match the pattern
	bindings := s.Match(rule.LHS, expr)
	if bindings == nil {
		return false
	}

	// Apply the rewrite by substituting bindings into RHS
	result := s.Substitute(rule.RHS, bindings)
	if result == nil {
		return false
	}

	// Add result to e-graph
	newID, err := s.EGraph.Add(result)
	if err != nil {
		return false
	}

	// Merge with original class
	if newID != classID {
		s.EGraph.Merge(classID, newID)
		s.Stats.ClassesMerged++
		return true
	}

	return false
}

// Match attempts to match a pattern against an expression.
// Returns bindings map if successful, nil otherwise.
func (s *Saturator) Match(pattern, expr json.RawMessage) map[string]json.RawMessage {
	bindings := make(map[string]json.RawMessage)
	if s.matchRecursive(pattern, expr, bindings) {
		return bindings
	}
	return nil
}

// matchRecursive performs recursive pattern matching.
func (s *Saturator) matchRecursive(pattern, expr json.RawMessage, bindings map[string]json.RawMessage) bool {
	// Check for wildcard pattern (string starting with $)
	var patternStr string
	if json.Unmarshal(pattern, &patternStr) == nil {
		if len(patternStr) > 0 && patternStr[0] == '$' {
			name := patternStr[1:]
			// Check if already bound
			if existing, ok := bindings[name]; ok {
				return string(existing) == string(expr)
			}
			// Bind the wildcard
			bindings[name] = expr
			return true
		}
	}

	// Parse both as generic JSON
	var patternData, exprData interface{}
	if err := json.Unmarshal(pattern, &patternData); err != nil {
		return false
	}
	if err := json.Unmarshal(expr, &exprData); err != nil {
		return false
	}

	return s.matchValues(patternData, exprData, bindings)
}

// matchValues matches two parsed JSON values.
func (s *Saturator) matchValues(pattern, expr interface{}, bindings map[string]json.RawMessage) bool {
	switch p := pattern.(type) {
	case string:
		// Check for wildcard
		if len(p) > 0 && p[0] == '$' {
			name := p[1:]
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
		if !ok || len(p) != len(em) {
			return false
		}
		for key, pval := range p {
			eval, exists := em[key]
			if !exists || !s.matchValues(pval, eval, bindings) {
				return false
			}
		}
		return true

	case []interface{}:
		ea, ok := expr.([]interface{})
		if !ok || len(p) != len(ea) {
			return false
		}
		for i, pval := range p {
			if !s.matchValues(pval, ea[i], bindings) {
				return false
			}
		}
		return true
	}

	return false
}

// Substitute applies bindings to a template.
// Returns the substituted expression or nil on error.
func (s *Saturator) Substitute(template json.RawMessage, bindings map[string]json.RawMessage) json.RawMessage {
	var data interface{}
	if err := json.Unmarshal(template, &data); err != nil {
		return nil
	}

	result := s.substituteValue(data, bindings)
	out, err := json.Marshal(result)
	if err != nil {
		return nil
	}
	return out
}

// substituteValue recursively substitutes bindings in a value.
func (s *Saturator) substituteValue(val interface{}, bindings map[string]json.RawMessage) interface{} {
	switch v := val.(type) {
	case string:
		if len(v) > 0 && v[0] == '$' {
			name := v[1:]
			if bound, ok := bindings[name]; ok {
				var result interface{}
				json.Unmarshal(bound, &result)
				return result
			}
		}
		return v

	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, inner := range v {
			result[key] = s.substituteValue(inner, bindings)
		}
		return result

	case []interface{}:
		result := make([]interface{}, len(v))
		for i, elem := range v {
			result[i] = s.substituteValue(elem, bindings)
		}
		return result

	default:
		return v
	}
}

// ExtractBest extracts the best (lowest cost) expression from the e-graph.
func (s *Saturator) ExtractBest(rootID ClassID) (json.RawMessage, float64, error) {
	// Run extraction with cost-based selection
	s.EGraph.mu.RLock()
	defer s.EGraph.mu.RUnlock()

	class := s.EGraph.classes[rootID]
	if class == nil {
		return nil, 0, fmt.Errorf("class %d not found", rootID)
	}

	expr, err := s.EGraph.extractLocked(rootID)
	return expr, class.Data.Cost, err
}

// ExtractAll extracts all unique expressions from a class up to a limit.
func (s *Saturator) ExtractAll(rootID ClassID, limit int) ([]json.RawMessage, error) {
	s.EGraph.mu.RLock()
	defer s.EGraph.mu.RUnlock()

	class := s.EGraph.classes[rootID]
	if class == nil {
		return nil, fmt.Errorf("class %d not found", rootID)
	}

	var results []json.RawMessage
	seen := make(map[string]bool)

	for _, node := range class.Nodes {
		if len(results) >= limit {
			break
		}

		expr, err := s.EGraph.nodeToJSON(node)
		if err != nil {
			continue
		}

		key := string(expr)
		if !seen[key] {
			seen[key] = true
			results = append(results, expr)
		}
	}

	return results, nil
}

// GetStats returns saturation statistics.
func (s *Saturator) GetStats() SaturationStats {
	return s.Stats
}

// log outputs a log message if verbose mode is enabled.
func (s *Saturator) log(format string, args ...interface{}) {
	if s.Config.Verbose {
		fmt.Printf("[saturation] "+format+"\n", args...)
	}
}

// EGraphOptimizer uses e-graphs for expression optimization.
type EGraphOptimizer struct {
	// Rules for optimization.
	Rules []*EGraphRule

	// Config for the optimizer.
	Config SaturationConfig
}

// NewEGraphOptimizer creates a new e-graph optimizer.
func NewEGraphOptimizer(config SaturationConfig) *EGraphOptimizer {
	return &EGraphOptimizer{
		Config: config,
	}
}

// AddRules adds rewrite rules.
func (opt *EGraphOptimizer) AddRules(rules ...*EGraphRule) {
	opt.Rules = append(opt.Rules, rules...)
}

// AddRule adds a single rewrite rule by name and patterns.
func (opt *EGraphOptimizer) AddRule(name string, lhs, rhs interface{}, bidirectional bool) error {
	lhsJSON, err := json.Marshal(lhs)
	if err != nil {
		return err
	}
	rhsJSON, err := json.Marshal(rhs)
	if err != nil {
		return err
	}

	rule := &EGraphRule{
		Name:          name,
		LHS:           lhsJSON,
		RHS:           rhsJSON,
		Bidirectional: bidirectional,
	}
	opt.Rules = append(opt.Rules, rule)

	// If bidirectional, add reverse rule
	if bidirectional {
		reverse := &EGraphRule{
			Name: name + "_rev",
			LHS:  rhsJSON,
			RHS:  lhsJSON,
		}
		opt.Rules = append(opt.Rules, reverse)
	}

	return nil
}

// Optimize optimizes an expression using equality saturation.
func (opt *EGraphOptimizer) Optimize(ctx context.Context, expr json.RawMessage) (json.RawMessage, float64, error) {
	// Create new e-graph
	eg := NewEGraph()

	// Add expression to e-graph
	rootID, err := eg.Add(expr)
	if err != nil {
		return nil, 0, fmt.Errorf("adding expression: %w", err)
	}

	// Create saturator
	sat := NewSaturator(eg, opt.Config)
	sat.Rules = opt.Rules

	// Run saturation
	if err := sat.Saturate(ctx); err != nil && ctx.Err() == nil {
		return nil, 0, fmt.Errorf("saturation: %w", err)
	}

	// Extract best expression
	return sat.ExtractBest(rootID)
}

// OptimizeMultiple optimizes an expression and returns multiple alternatives.
func (opt *EGraphOptimizer) OptimizeMultiple(ctx context.Context, expr json.RawMessage, count int) ([]json.RawMessage, error) {
	// Create new e-graph
	eg := NewEGraph()

	// Add expression to e-graph
	rootID, err := eg.Add(expr)
	if err != nil {
		return nil, fmt.Errorf("adding expression: %w", err)
	}

	// Create saturator
	sat := NewSaturator(eg, opt.Config)
	sat.Rules = opt.Rules

	// Run saturation
	if err := sat.Saturate(ctx); err != nil && ctx.Err() == nil {
		return nil, fmt.Errorf("saturation: %w", err)
	}

	// Extract all alternatives
	return sat.ExtractAll(rootID, count)
}

// CompareExpressions checks if two expressions are equivalent using e-graphs.
func (opt *EGraphOptimizer) CompareExpressions(ctx context.Context, a, b json.RawMessage) (bool, error) {
	// Create new e-graph
	eg := NewEGraph()

	// Add both expressions
	idA, err := eg.Add(a)
	if err != nil {
		return false, err
	}

	idB, err := eg.Add(b)
	if err != nil {
		return false, err
	}

	// If already in same class, they're equivalent
	if idA == idB {
		return true, nil
	}

	// Run saturation
	sat := NewSaturator(eg, opt.Config)
	sat.Rules = opt.Rules

	if err := sat.Saturate(ctx); err != nil && ctx.Err() == nil {
		return false, err
	}

	// Check if they ended up in the same class
	return eg.find(idA) == eg.find(idB), nil
}
