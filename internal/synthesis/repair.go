// Package synthesis provides counterexample-guided inductive synthesis (CEGIS) for proof repair.
package synthesis

import (
	"encoding/json"
	"strings"

	"github.com/neurosymbolic/validator/internal/lean"
)

// RepairEngine generates repair actions based on verification diagnostics.
type RepairEngine struct {
	strategies []RepairStrategy
}

// NewRepairEngine creates a new repair engine with default strategies.
func NewRepairEngine() *RepairEngine {
	return &RepairEngine{
		strategies: defaultStrategies(),
	}
}

// RepairStrategy defines a repair strategy.
type RepairStrategy interface {
	// Name returns the strategy name.
	Name() string

	// Applicable checks if this strategy applies to the given diagnostics.
	Applicable(diagnostics []lean.EnhancedDiagnostic) bool

	// GenerateRepairs generates repair actions.
	GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction
}

// RepairAction represents a single repair action.
type RepairAction struct {
	// Name identifies the repair action.
	Name string `json:"name"`

	// Description explains what this repair does.
	Description string `json:"description"`

	// Confidence is how likely this repair will succeed (0.0-1.0).
	Confidence float64 `json:"confidence"`

	// Category classifies the repair type.
	Category RepairCategory `json:"category"`

	// applyFn is the function that applies the repair.
	applyFn func(json.RawMessage) json.RawMessage
}

// RepairCategory classifies repair actions.
type RepairCategory string

const (
	// CategoryOperatorReplace replaces an operator with an alternative.
	CategoryOperatorReplace RepairCategory = "operator_replace"
	// CategoryGuardAdd adds a guard condition.
	CategoryGuardAdd RepairCategory = "guard_add"
	// CategoryTermReplace replaces a term.
	CategoryTermReplace RepairCategory = "term_replace"
	// CategoryStructuralChange changes expression structure.
	CategoryStructuralChange RepairCategory = "structural_change"
	// CategoryBoundAdjust adjusts numeric bounds.
	CategoryBoundAdjust RepairCategory = "bound_adjust"
)

// Apply applies the repair action to a candidate.
func (r *RepairAction) Apply(candidate json.RawMessage) json.RawMessage {
	if r.applyFn == nil {
		return candidate
	}
	return r.applyFn(candidate)
}

// GenerateRepairs generates repair actions for a failed candidate.
func (e *RepairEngine) GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction {
	var repairs []RepairAction

	for _, strategy := range e.strategies {
		if strategy.Applicable(diagnostics) {
			strategyRepairs := strategy.GenerateRepairs(candidate, diagnostics)
			repairs = append(repairs, strategyRepairs...)
		}
	}

	// Sort by confidence
	for i := 0; i < len(repairs)-1; i++ {
		for j := 0; j < len(repairs)-i-1; j++ {
			if repairs[j].Confidence < repairs[j+1].Confidence {
				repairs[j], repairs[j+1] = repairs[j+1], repairs[j]
			}
		}
	}

	return repairs
}

// AddStrategy adds a custom repair strategy.
func (e *RepairEngine) AddStrategy(strategy RepairStrategy) {
	e.strategies = append(e.strategies, strategy)
}

// defaultStrategies returns the default set of repair strategies.
func defaultStrategies() []RepairStrategy {
	return []RepairStrategy{
		&operatorReplaceStrategy{},
		&guardAddStrategy{},
		&termModifyStrategy{},
		&boundAdjustStrategy{},
	}
}

// operatorReplaceStrategy replaces arithmetic/logic operators.
type operatorReplaceStrategy struct{}

func (s *operatorReplaceStrategy) Name() string {
	return "operator_replace"
}

func (s *operatorReplaceStrategy) Applicable(diagnostics []lean.EnhancedDiagnostic) bool {
	for _, d := range diagnostics {
		if d.Category == lean.CategoryTacticFailed || d.Category == lean.CategoryGoalNotProved {
			return true
		}
	}
	return false
}

func (s *operatorReplaceStrategy) GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction {
	var repairs []RepairAction

	// Operator replacement pairs
	replacements := []struct {
		from, to   string
		confidence float64
	}{
		{"add", "sub", 0.3},
		{"sub", "add", 0.3},
		{"mul", "div", 0.2},
		{"div", "mul", 0.2},
		{"le", "lt", 0.4},
		{"lt", "le", 0.4},
		{"ge", "gt", 0.4},
		{"gt", "ge", 0.4},
		{"pred", "succ", 0.3},
		{"succ", "pred", 0.3},
	}

	for _, repl := range replacements {
		if strings.Contains(string(candidate), `"`+repl.from+`"`) {
			repairs = append(repairs, RepairAction{
				Name:        "replace_" + repl.from + "_with_" + repl.to,
				Description: "Replace " + repl.from + " operator with " + repl.to,
				Confidence:  repl.confidence,
				Category:    CategoryOperatorReplace,
				applyFn: func(from, to string) func(json.RawMessage) json.RawMessage {
					return func(c json.RawMessage) json.RawMessage {
						return json.RawMessage(strings.Replace(string(c), `"`+from+`"`, `"`+to+`"`, 1))
					}
				}(repl.from, repl.to),
			})
		}
	}

	return repairs
}

// guardAddStrategy adds guard conditions.
type guardAddStrategy struct{}

func (s *guardAddStrategy) Name() string {
	return "guard_add"
}

func (s *guardAddStrategy) Applicable(diagnostics []lean.EnhancedDiagnostic) bool {
	for _, d := range diagnostics {
		// Look for errors that might benefit from guards
		if d.Category == lean.CategoryGoalNotProved {
			return true
		}
	}
	return false
}

func (s *guardAddStrategy) GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction {
	var repairs []RepairAction

	// Try adding common guards
	guards := []struct {
		condition  string
		desc       string
		confidence float64
	}{
		{`{"gt": [{"var": "s"}, {"nat": 0}]}`, "s > 0", 0.4},
		{`{"le": [{"var": "s"}, {"nat": 0}]}`, "s <= 0 (goal check)", 0.3},
		{`{"ne": [{"var": "s"}, {"nat": 0}]}`, "s != 0", 0.35},
	}

	for _, guard := range guards {
		repairs = append(repairs, RepairAction{
			Name:        "add_guard_" + guard.desc,
			Description: "Add guard condition: " + guard.desc,
			Confidence:  guard.confidence,
			Category:    CategoryGuardAdd,
			applyFn: func(guardExpr string) func(json.RawMessage) json.RawMessage {
				return func(c json.RawMessage) json.RawMessage {
					// Wrap in if-then-else with identity as else branch
					return json.RawMessage(`{"if": [` + guardExpr + `, ` + string(c) + `, {"var": "s"}]}`)
				}
			}(guard.condition),
		})
	}

	return repairs
}

// termModifyStrategy modifies terms in the expression.
type termModifyStrategy struct{}

func (s *termModifyStrategy) Name() string {
	return "term_modify"
}

func (s *termModifyStrategy) Applicable(diagnostics []lean.EnhancedDiagnostic) bool {
	return true // Always applicable
}

func (s *termModifyStrategy) GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction {
	var repairs []RepairAction

	// Try wrapping in common functions
	wrappers := []struct {
		wrap       func(string) string
		name       string
		confidence float64
	}{
		{func(c string) string { return `{"pred": ` + c + `}` }, "wrap_pred", 0.25},
		{func(c string) string { return `{"succ": ` + c + `}` }, "wrap_succ", 0.25},
	}

	for _, w := range wrappers {
		repairs = append(repairs, RepairAction{
			Name:        w.name,
			Description: "Wrap expression in " + w.name,
			Confidence:  w.confidence,
			Category:    CategoryTermReplace,
			applyFn: func(wrapper func(string) string) func(json.RawMessage) json.RawMessage {
				return func(c json.RawMessage) json.RawMessage {
					return json.RawMessage(wrapper(string(c)))
				}
			}(w.wrap),
		})
	}

	return repairs
}

// boundAdjustStrategy adjusts numeric bounds.
type boundAdjustStrategy struct{}

func (s *boundAdjustStrategy) Name() string {
	return "bound_adjust"
}

func (s *boundAdjustStrategy) Applicable(diagnostics []lean.EnhancedDiagnostic) bool {
	for _, d := range diagnostics {
		// Look for comparison-related errors
		msg := strings.ToLower(d.Message)
		if strings.Contains(msg, "bound") || strings.Contains(msg, "less") || strings.Contains(msg, "greater") {
			return true
		}
	}
	return false
}

func (s *boundAdjustStrategy) GenerateRepairs(candidate json.RawMessage, diagnostics []lean.EnhancedDiagnostic) []RepairAction {
	var repairs []RepairAction

	// Try adjusting numeric constants
	adjustments := []struct {
		from, to   string
		confidence float64
	}{
		{`{"nat": 0}`, `{"nat": 1}`, 0.3},
		{`{"nat": 1}`, `{"nat": 0}`, 0.3},
		{`{"nat": 1}`, `{"nat": 2}`, 0.2},
	}

	for _, adj := range adjustments {
		if strings.Contains(string(candidate), adj.from) {
			repairs = append(repairs, RepairAction{
				Name:        "adjust_" + adj.from + "_to_" + adj.to,
				Description: "Adjust constant " + adj.from + " to " + adj.to,
				Confidence:  adj.confidence,
				Category:    CategoryBoundAdjust,
				applyFn: func(from, to string) func(json.RawMessage) json.RawMessage {
					return func(c json.RawMessage) json.RawMessage {
						return json.RawMessage(strings.Replace(string(c), from, to, 1))
					}
				}(adj.from, adj.to),
			})
		}
	}

	return repairs
}

// RepairSummary provides a summary of repair attempts.
type RepairSummary struct {
	TotalAttempts      int
	SuccessfulRepairs  int
	ByCategory         map[RepairCategory]int
	MostEffective      string
	AverageConfidence  float64
}

// SummarizeRepairs creates a summary of repair history.
func SummarizeRepairs(history []RepairAction) RepairSummary {
	summary := RepairSummary{
		TotalAttempts: len(history),
		ByCategory:    make(map[RepairCategory]int),
	}

	if len(history) == 0 {
		return summary
	}

	var totalConfidence float64
	for _, repair := range history {
		summary.ByCategory[repair.Category]++
		totalConfidence += repair.Confidence
	}

	summary.AverageConfidence = totalConfidence / float64(len(history))

	// Find most common category
	maxCount := 0
	for cat, count := range summary.ByCategory {
		if count > maxCount {
			maxCount = count
			summary.MostEffective = string(cat)
		}
	}

	return summary
}
