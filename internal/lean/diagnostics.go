// Package lean provides Lean 4 subprocess management and diagnostics.
package lean

import (
	"regexp"
	"strings"
)

// DiagnosticCategory categorizes error types for CEGIS repair.
type DiagnosticCategory string

const (
	// CategoryTypeError indicates a type mismatch.
	CategoryTypeError DiagnosticCategory = "type_error"
	// CategoryUnknownIdent indicates an unknown identifier.
	CategoryUnknownIdent DiagnosticCategory = "unknown_identifier"
	// CategoryTacticFailed indicates a tactic failure.
	CategoryTacticFailed DiagnosticCategory = "tactic_failed"
	// CategoryGoalNotProved indicates an unproved goal.
	CategoryGoalNotProved DiagnosticCategory = "goal_not_proved"
	// CategorySyntaxError indicates a syntax error.
	CategorySyntaxError DiagnosticCategory = "syntax_error"
	// CategoryTimeout indicates a timeout.
	CategoryTimeout DiagnosticCategory = "timeout"
	// CategoryOther indicates an uncategorized error.
	CategoryOther DiagnosticCategory = "other"
)

// EnhancedDiagnostic extends Diagnostic with additional information.
type EnhancedDiagnostic struct {
	Diagnostic

	// Category classifies the error type.
	Category DiagnosticCategory `json:"category"`

	// Context provides additional context extracted from the error.
	Context DiagnosticContext `json:"context,omitempty"`

	// Suggestions are possible repair actions.
	Suggestions []RepairSuggestion `json:"suggestions,omitempty"`
}

// DiagnosticContext holds extracted context from error messages.
type DiagnosticContext struct {
	// ExpectedType is the type that was expected (for type errors).
	ExpectedType string `json:"expected_type,omitempty"`
	// ActualType is the actual type found (for type errors).
	ActualType string `json:"actual_type,omitempty"`
	// Identifier is the unknown identifier (for ident errors).
	Identifier string `json:"identifier,omitempty"`
	// TacticName is the failed tactic name.
	TacticName string `json:"tactic_name,omitempty"`
	// GoalState is the remaining goal (for unproved goals).
	GoalState string `json:"goal_state,omitempty"`
	// FullMessage preserves the complete error message.
	FullMessage string `json:"full_message,omitempty"`
}

// RepairSuggestion suggests a repair action.
type RepairSuggestion struct {
	// Action is the type of repair (e.g., "add_import", "change_type").
	Action string `json:"action"`
	// Description explains the suggestion.
	Description string `json:"description"`
	// Value is the suggested value (context-dependent).
	Value string `json:"value,omitempty"`
	// Confidence is how confident we are in this suggestion (0.0-1.0).
	Confidence float64 `json:"confidence"`
}

// DiagnosticsParser provides enhanced parsing of Lean diagnostics.
type DiagnosticsParser struct {
	patterns map[DiagnosticCategory]*regexp.Regexp
}

// NewDiagnosticsParser creates a new diagnostics parser.
func NewDiagnosticsParser() *DiagnosticsParser {
	return &DiagnosticsParser{
		patterns: map[DiagnosticCategory]*regexp.Regexp{
			CategoryTypeError:     regexp.MustCompile(`type mismatch|has type.*but is expected to have type|application type mismatch`),
			CategoryUnknownIdent:  regexp.MustCompile(`unknown identifier|unknown constant|unknown namespace`),
			CategoryTacticFailed:  regexp.MustCompile(`tactic '(\w+)' failed|unsolved goals`),
			CategoryGoalNotProved: regexp.MustCompile(`unsolved goals|goals.*remaining|failed to synthesize`),
			CategorySyntaxError:   regexp.MustCompile(`expected|unexpected token|parse error`),
			CategoryTimeout:       regexp.MustCompile(`timeout|maxHeartbeats|deterministic timeout`),
		},
	}
}

// Parse converts basic diagnostics to enhanced diagnostics.
func (p *DiagnosticsParser) Parse(diagnostics []Diagnostic) []EnhancedDiagnostic {
	result := make([]EnhancedDiagnostic, 0, len(diagnostics))

	for _, d := range diagnostics {
		enhanced := p.enhance(d)
		result = append(result, enhanced)
	}

	return result
}

// ParseOutput parses raw Lean output into enhanced diagnostics.
func (p *DiagnosticsParser) ParseOutput(stderr string) []EnhancedDiagnostic {
	basic := parseDiagnostics(stderr)
	return p.Parse(basic)
}

// enhance converts a basic diagnostic to an enhanced one.
func (p *DiagnosticsParser) enhance(d Diagnostic) EnhancedDiagnostic {
	enhanced := EnhancedDiagnostic{
		Diagnostic: d,
		Category:   p.categorize(d.Message),
		Context: DiagnosticContext{
			FullMessage: d.Message,
		},
	}

	// Extract context based on category
	p.extractContext(&enhanced)

	// Generate suggestions
	enhanced.Suggestions = p.generateSuggestions(enhanced)

	return enhanced
}

// categorize determines the error category from the message.
func (p *DiagnosticsParser) categorize(message string) DiagnosticCategory {
	msg := strings.ToLower(message)

	for category, pattern := range p.patterns {
		if pattern.MatchString(msg) {
			return category
		}
	}

	return CategoryOther
}

// extractContext extracts structured information from the error message.
func (p *DiagnosticsParser) extractContext(ed *EnhancedDiagnostic) {
	msg := ed.Message

	switch ed.Category {
	case CategoryTypeError:
		p.extractTypeErrorContext(ed, msg)
	case CategoryUnknownIdent:
		p.extractUnknownIdentContext(ed, msg)
	case CategoryTacticFailed:
		p.extractTacticContext(ed, msg)
	case CategoryGoalNotProved:
		p.extractGoalContext(ed, msg)
	}
}

// extractTypeErrorContext extracts type information from type errors.
func (p *DiagnosticsParser) extractTypeErrorContext(ed *EnhancedDiagnostic, msg string) {
	// Pattern: "has type X but is expected to have type Y"
	typePattern := regexp.MustCompile(`has type\s+(.+?)\s+but is expected to have type\s+(.+)`)
	if matches := typePattern.FindStringSubmatch(msg); len(matches) >= 3 {
		ed.Context.ActualType = strings.TrimSpace(matches[1])
		ed.Context.ExpectedType = strings.TrimSpace(matches[2])
	}
}

// extractUnknownIdentContext extracts identifier from unknown ident errors.
func (p *DiagnosticsParser) extractUnknownIdentContext(ed *EnhancedDiagnostic, msg string) {
	// Pattern: "unknown identifier 'foo'" or "unknown constant 'foo'"
	identPattern := regexp.MustCompile(`unknown (?:identifier|constant|namespace)\s+'([^']+)'`)
	if matches := identPattern.FindStringSubmatch(msg); len(matches) >= 2 {
		ed.Context.Identifier = matches[1]
	}
}

// extractTacticContext extracts tactic name from tactic failures.
func (p *DiagnosticsParser) extractTacticContext(ed *EnhancedDiagnostic, msg string) {
	// Pattern: "tactic 'simp' failed"
	tacticPattern := regexp.MustCompile(`tactic\s+'(\w+)'\s+failed`)
	if matches := tacticPattern.FindStringSubmatch(msg); len(matches) >= 2 {
		ed.Context.TacticName = matches[1]
	}
}

// extractGoalContext extracts goal state from unsolved goals.
func (p *DiagnosticsParser) extractGoalContext(ed *EnhancedDiagnostic, msg string) {
	// Look for goal state after "unsolved goals"
	if idx := strings.Index(msg, "unsolved goals"); idx >= 0 {
		goalPart := msg[idx:]
		// Find the goal type (often after ⊢ or :)
		if turnstile := strings.Index(goalPart, "⊢"); turnstile >= 0 {
			ed.Context.GoalState = strings.TrimSpace(goalPart[turnstile+3:])
		}
	}
}

// generateSuggestions creates repair suggestions based on the error.
func (p *DiagnosticsParser) generateSuggestions(ed EnhancedDiagnostic) []RepairSuggestion {
	var suggestions []RepairSuggestion

	switch ed.Category {
	case CategoryTypeError:
		if ed.Context.ExpectedType != "" {
			suggestions = append(suggestions, RepairSuggestion{
				Action:      "cast_type",
				Description: "Cast expression to expected type",
				Value:       ed.Context.ExpectedType,
				Confidence:  0.5,
			})
		}

	case CategoryUnknownIdent:
		if ed.Context.Identifier != "" {
			suggestions = append(suggestions, RepairSuggestion{
				Action:      "add_import",
				Description: "Add missing import for identifier",
				Value:       ed.Context.Identifier,
				Confidence:  0.3,
			})
			suggestions = append(suggestions, RepairSuggestion{
				Action:      "define_identifier",
				Description: "Define the missing identifier",
				Value:       ed.Context.Identifier,
				Confidence:  0.4,
			})
		}

	case CategoryTacticFailed:
		suggestions = append(suggestions, RepairSuggestion{
			Action:      "try_alternative_tactic",
			Description: "Try a different tactic",
			Value:       p.suggestAlternativeTactic(ed.Context.TacticName),
			Confidence:  0.4,
		})

	case CategoryGoalNotProved:
		suggestions = append(suggestions, RepairSuggestion{
			Action:      "add_hypothesis",
			Description: "Add a helper hypothesis or lemma",
			Confidence:  0.3,
		})
		suggestions = append(suggestions, RepairSuggestion{
			Action:      "strengthen_invariant",
			Description: "Strengthen the invariant",
			Confidence:  0.3,
		})

	case CategoryTimeout:
		suggestions = append(suggestions, RepairSuggestion{
			Action:      "increase_timeout",
			Description: "Increase proof timeout",
			Confidence:  0.7,
		})
		suggestions = append(suggestions, RepairSuggestion{
			Action:      "simplify_proof",
			Description: "Simplify the proof structure",
			Confidence:  0.4,
		})
	}

	return suggestions
}

// suggestAlternativeTactic suggests an alternative to a failed tactic.
func (p *DiagnosticsParser) suggestAlternativeTactic(failedTactic string) string {
	alternatives := map[string]string{
		"simp":     "simp_all",
		"simp_all": "simp [*]",
		"rfl":      "rfl <;> simp",
		"exact":    "apply",
		"apply":    "exact",
		"trivial":  "simp",
		"decide":   "native_decide",
		"omega":    "linarith",
	}

	if alt, ok := alternatives[failedTactic]; ok {
		return alt
	}
	return "decide"
}

// SummarizeErrors creates a summary of errors for reporting.
func SummarizeErrors(diagnostics []EnhancedDiagnostic) map[DiagnosticCategory]int {
	summary := make(map[DiagnosticCategory]int)
	for _, d := range diagnostics {
		if d.Severity == "error" {
			summary[d.Category]++
		}
	}
	return summary
}

// HasCriticalErrors checks if there are errors that prevent proof.
func HasCriticalErrors(diagnostics []EnhancedDiagnostic) bool {
	for _, d := range diagnostics {
		if d.Severity == "error" {
			switch d.Category {
			case CategorySyntaxError, CategoryTypeError, CategoryUnknownIdent:
				return true
			}
		}
	}
	return false
}

// GetRepairableErrors returns errors that might be repairable.
func GetRepairableErrors(diagnostics []EnhancedDiagnostic) []EnhancedDiagnostic {
	var repairable []EnhancedDiagnostic
	for _, d := range diagnostics {
		if d.Severity == "error" && len(d.Suggestions) > 0 {
			repairable = append(repairable, d)
		}
	}
	return repairable
}
