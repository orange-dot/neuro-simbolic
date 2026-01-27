// Package diagnostic provides visualization for proof diagnostics.
package diagnostic

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/neurosymbolic/validator/internal/lean"
)

// Counterexample represents a concrete witness to a failed proof.
type Counterexample struct {
	// Variable is the name of the variable in the counterexample.
	Variable string `json:"variable"`
	// Value is the concrete value that causes the failure.
	Value string `json:"value"`
	// Type is the type of the variable.
	Type string `json:"type"`
	// Constraint is the violated constraint.
	Constraint string `json:"constraint"`
}

// VisualizationResult holds the processed diagnostic visualization.
type VisualizationResult struct {
	// Summary is a one-line summary of the failure.
	Summary string `json:"summary"`
	// Counterexamples are the extracted counterexamples from diagnostics.
	Counterexamples []Counterexample `json:"counterexamples,omitempty"`
	// Suggestion is a potential fix suggestion.
	Suggestion string `json:"suggestion,omitempty"`
	// RawDiagnostic preserves the original diagnostic text.
	RawDiagnostic string `json:"raw_diagnostic"`
}

// Visualizer provides visualization capabilities for proof diagnostics.
type Visualizer struct {
	// patterns for parsing counterexample values
	counterexamplePatterns []*regexp.Regexp
	// patterns for extracting variable assignments
	assignmentPattern *regexp.Regexp
	// patterns for extracting type info
	typePattern *regexp.Regexp
}

// NewVisualizer creates a new Visualizer instance.
func NewVisualizer() *Visualizer {
	return &Visualizer{
		counterexamplePatterns: []*regexp.Regexp{
			// Pattern: "counterexample: x = 5"
			regexp.MustCompile(`counterexample:\s*(\w+)\s*=\s*([^\s,;]+)`),
			// Pattern: "witness: x := 5"
			regexp.MustCompile(`witness:\s*(\w+)\s*:=\s*([^\s,;]+)`),
			// Pattern: "example: x = 5 violates ..."
			regexp.MustCompile(`example:\s*(\w+)\s*=\s*([^\s,;]+)\s+violates`),
			// Pattern: "found x = 5 which fails"
			regexp.MustCompile(`found\s+(\w+)\s*=\s*([^\s,;]+)\s+which`),
			// Pattern: Lean-style "case x => 5"
			regexp.MustCompile(`case\s+(\w+)\s*=>\s*([^\s,;]+)`),
			// Pattern: assignment in goal state "x : Nat := 5"
			regexp.MustCompile(`(\w+)\s*:\s*\w+\s*:=\s*([^\s,;]+)`),
		},
		assignmentPattern: regexp.MustCompile(`(\w+)\s*(?:=|:=)\s*([^\s,;]+)`),
		typePattern:       regexp.MustCompile(`(\w+)\s*:\s*(\w+)`),
	}
}

// Visualize processes enhanced diagnostics and produces a visualization result.
func (v *Visualizer) Visualize(diagnostics []lean.EnhancedDiagnostic) *VisualizationResult {
	if len(diagnostics) == 0 {
		return &VisualizationResult{
			Summary:       "No diagnostics to visualize",
			RawDiagnostic: "",
		}
	}

	result := &VisualizationResult{
		Counterexamples: make([]Counterexample, 0),
	}

	// Collect raw diagnostics
	var rawParts []string
	var errorMessages []string
	var categories []lean.DiagnosticCategory

	for _, diag := range diagnostics {
		if diag.Severity == "error" {
			rawParts = append(rawParts, diag.Message)
			errorMessages = append(errorMessages, diag.Message)
			categories = append(categories, diag.Category)

			// Extract counterexamples from the message
			ces := v.parseAllCounterexamples(diag)
			result.Counterexamples = append(result.Counterexamples, ces...)
		}
	}

	result.RawDiagnostic = strings.Join(rawParts, "\n")

	// Generate summary based on error categories
	result.Summary = v.generateSummary(diagnostics, categories)

	// Generate suggestion based on primary error type
	if len(categories) > 0 {
		result.Suggestion = v.suggestFix(categories[0], diagnostics)
	}

	return result
}

// parseAllCounterexamples extracts counterexamples from a diagnostic.
func (v *Visualizer) parseAllCounterexamples(diag lean.EnhancedDiagnostic) []Counterexample {
	var counterexamples []Counterexample
	msg := diag.Message

	// Try each pattern
	for _, pattern := range v.counterexamplePatterns {
		matches := pattern.FindAllStringSubmatch(msg, -1)
		for _, match := range matches {
			if len(match) >= 3 {
				ce := Counterexample{
					Variable: match[1],
					Value:    match[2],
				}
				// Try to extract type
				if diag.Context.ExpectedType != "" {
					ce.Type = diag.Context.ExpectedType
				}
				// Try to extract constraint from context
				ce.Constraint = v.extractConstraint(msg, ce.Variable)
				counterexamples = append(counterexamples, ce)
			}
		}
	}

	// Also extract from goal state if present
	if diag.Context.GoalState != "" {
		ces := v.parseCounterexamplesFromGoal(diag.Context.GoalState)
		counterexamples = append(counterexamples, ces...)
	}

	return counterexamples
}

// parseCounterexample parses a counterexample from a message string.
func parseCounterexample(msg string) *Counterexample {
	v := NewVisualizer()

	for _, pattern := range v.counterexamplePatterns {
		matches := pattern.FindStringSubmatch(msg)
		if len(matches) >= 3 {
			return &Counterexample{
				Variable:   matches[1],
				Value:      matches[2],
				Constraint: v.extractConstraint(msg, matches[1]),
			}
		}
	}

	return nil
}

// parseCounterexamplesFromGoal extracts counterexamples from goal state.
func (v *Visualizer) parseCounterexamplesFromGoal(goalState string) []Counterexample {
	var counterexamples []Counterexample

	// Look for variable assignments in the goal
	matches := v.assignmentPattern.FindAllStringSubmatch(goalState, -1)
	for _, match := range matches {
		if len(match) >= 3 {
			ce := Counterexample{
				Variable: match[1],
				Value:    match[2],
			}
			counterexamples = append(counterexamples, ce)
		}
	}

	return counterexamples
}

// extractConstraint attempts to extract the violated constraint from the message.
func (v *Visualizer) extractConstraint(msg, variable string) string {
	// Look for patterns like "violates X" or "fails X" or "expected X"
	patterns := []string{
		`violates\s+([^,\n]+)`,
		`fails\s+([^,\n]+)`,
		`expected\s+([^,\n]+)`,
		`but got\s+([^,\n]+)`,
		`required\s+([^,\n]+)`,
	}

	for _, patStr := range patterns {
		pattern := regexp.MustCompile(patStr)
		if matches := pattern.FindStringSubmatch(msg); len(matches) >= 2 {
			return strings.TrimSpace(matches[1])
		}
	}

	return ""
}

// generateSummary creates a one-line summary of the diagnostics.
func (v *Visualizer) generateSummary(diagnostics []lean.EnhancedDiagnostic, categories []lean.DiagnosticCategory) string {
	if len(diagnostics) == 0 {
		return "No errors found"
	}

	// Count errors by category
	categoryCounts := make(map[lean.DiagnosticCategory]int)
	for _, cat := range categories {
		categoryCounts[cat]++
	}

	// Build summary based on primary issues
	var parts []string

	if count := categoryCounts[lean.CategoryTypeError]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d type error(s)", count))
	}
	if count := categoryCounts[lean.CategoryUnknownIdent]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d unknown identifier(s)", count))
	}
	if count := categoryCounts[lean.CategoryTacticFailed]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d tactic failure(s)", count))
	}
	if count := categoryCounts[lean.CategoryGoalNotProved]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d unproved goal(s)", count))
	}
	if count := categoryCounts[lean.CategorySyntaxError]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d syntax error(s)", count))
	}
	if count := categoryCounts[lean.CategoryTimeout]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d timeout(s)", count))
	}
	if count := categoryCounts[lean.CategoryOther]; count > 0 {
		parts = append(parts, fmt.Sprintf("%d other error(s)", count))
	}

	if len(parts) == 0 {
		return fmt.Sprintf("%d diagnostic(s) found", len(diagnostics))
	}

	return fmt.Sprintf("Proof failed: %s", strings.Join(parts, ", "))
}

// suggestFix generates a fix suggestion based on error type.
func suggestFix(errType string) string {
	suggestions := map[string]string{
		"type_error":         "Check type annotations and ensure expressions have compatible types. Consider using explicit type casts or adjusting function signatures.",
		"unknown_identifier": "Verify the identifier is defined and in scope. Check for typos or missing imports.",
		"tactic_failed":      "Try alternative tactics or provide more explicit proof steps. Consider breaking down complex goals.",
		"goal_not_proved":    "The proof is incomplete. Add intermediate lemmas or strengthen the invariant.",
		"syntax_error":       "Check for missing parentheses, brackets, or keywords. Verify Lean 4 syntax conventions.",
		"timeout":            "The proof search took too long. Simplify the proof or provide more hints to guide the prover.",
		"other":              "Review the error message for specific guidance. Check Lean documentation for similar issues.",
	}

	if suggestion, ok := suggestions[errType]; ok {
		return suggestion
	}
	return "Review the error message and consult Lean documentation."
}

// suggestFix generates a fix suggestion based on error category and context.
func (v *Visualizer) suggestFix(category lean.DiagnosticCategory, diagnostics []lean.EnhancedDiagnostic) string {
	// Get base suggestion
	baseSuggestion := suggestFix(string(category))

	// Enhance with context from diagnostics
	for _, diag := range diagnostics {
		if diag.Category == category {
			switch category {
			case lean.CategoryTypeError:
				if diag.Context.ExpectedType != "" && diag.Context.ActualType != "" {
					return fmt.Sprintf("%s The expression has type '%s' but expected '%s'.",
						baseSuggestion, diag.Context.ActualType, diag.Context.ExpectedType)
				}
			case lean.CategoryUnknownIdent:
				if diag.Context.Identifier != "" {
					return fmt.Sprintf("%s Missing identifier: '%s'.",
						baseSuggestion, diag.Context.Identifier)
				}
			case lean.CategoryTacticFailed:
				if diag.Context.TacticName != "" {
					return fmt.Sprintf("%s The tactic '%s' could not complete the proof.",
						baseSuggestion, diag.Context.TacticName)
				}
			case lean.CategoryGoalNotProved:
				if diag.Context.GoalState != "" {
					return fmt.Sprintf("%s Remaining goal: %s",
						baseSuggestion, diag.Context.GoalState)
				}
			}
			break
		}
	}

	return baseSuggestion
}

// FormatText formats a visualization result as human-readable text.
func FormatText(result *VisualizationResult) string {
	if result == nil {
		return "No visualization result"
	}

	var sb strings.Builder

	// Summary
	sb.WriteString("=== Proof Diagnostic Summary ===\n\n")
	sb.WriteString(result.Summary)
	sb.WriteString("\n\n")

	// Counterexamples
	if len(result.Counterexamples) > 0 {
		sb.WriteString("Counterexamples:\n")
		for i, ce := range result.Counterexamples {
			sb.WriteString(fmt.Sprintf("  %d. %s = %s", i+1, ce.Variable, ce.Value))
			if ce.Type != "" {
				sb.WriteString(fmt.Sprintf(" (type: %s)", ce.Type))
			}
			if ce.Constraint != "" {
				sb.WriteString(fmt.Sprintf("\n     Violated: %s", ce.Constraint))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	// Suggestion
	if result.Suggestion != "" {
		sb.WriteString("Suggested Fix:\n")
		sb.WriteString("  ")
		sb.WriteString(result.Suggestion)
		sb.WriteString("\n\n")
	}

	// Raw diagnostic
	if result.RawDiagnostic != "" {
		sb.WriteString("Raw Diagnostic:\n")
		for _, line := range strings.Split(result.RawDiagnostic, "\n") {
			sb.WriteString("  ")
			sb.WriteString(line)
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// FormatMarkdown formats a visualization result as markdown.
func FormatMarkdown(result *VisualizationResult) string {
	if result == nil {
		return "*No visualization result*"
	}

	var sb strings.Builder

	// Summary
	sb.WriteString("# Proof Diagnostic Summary\n\n")
	sb.WriteString("**")
	sb.WriteString(result.Summary)
	sb.WriteString("**\n\n")

	// Counterexamples
	if len(result.Counterexamples) > 0 {
		sb.WriteString("## Counterexamples\n\n")
		sb.WriteString("| Variable | Value | Type | Violated Constraint |\n")
		sb.WriteString("|----------|-------|------|--------------------|\n")
		for _, ce := range result.Counterexamples {
			typeStr := ce.Type
			if typeStr == "" {
				typeStr = "-"
			}
			constraintStr := ce.Constraint
			if constraintStr == "" {
				constraintStr = "-"
			}
			sb.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %s |\n",
				ce.Variable, ce.Value, typeStr, constraintStr))
		}
		sb.WriteString("\n")
	}

	// Suggestion
	if result.Suggestion != "" {
		sb.WriteString("## Suggested Fix\n\n")
		sb.WriteString("> ")
		sb.WriteString(result.Suggestion)
		sb.WriteString("\n\n")
	}

	// Raw diagnostic
	if result.RawDiagnostic != "" {
		sb.WriteString("## Raw Diagnostic\n\n")
		sb.WriteString("```\n")
		sb.WriteString(result.RawDiagnostic)
		sb.WriteString("\n```\n")
	}

	return sb.String()
}
