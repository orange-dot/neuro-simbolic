package diagnostic

import (
	"strings"
	"testing"

	"github.com/neurosymbolic/validator/internal/lean"
)

func TestNewVisualizer(t *testing.T) {
	v := NewVisualizer()
	if v == nil {
		t.Fatal("NewVisualizer returned nil")
	}
	if len(v.counterexamplePatterns) == 0 {
		t.Error("expected counterexample patterns to be initialized")
	}
	if v.assignmentPattern == nil {
		t.Error("expected assignment pattern to be initialized")
	}
	if v.typePattern == nil {
		t.Error("expected type pattern to be initialized")
	}
}

func TestVisualizeEmptyDiagnostics(t *testing.T) {
	v := NewVisualizer()
	result := v.Visualize(nil)

	if result == nil {
		t.Fatal("Visualize returned nil for empty input")
	}
	if result.Summary != "No diagnostics to visualize" {
		t.Errorf("unexpected summary: %s", result.Summary)
	}
	if len(result.Counterexamples) != 0 {
		t.Error("expected no counterexamples for empty input")
	}

	// Also test with empty slice
	result = v.Visualize([]lean.EnhancedDiagnostic{})
	if result.Summary != "No diagnostics to visualize" {
		t.Errorf("unexpected summary for empty slice: %s", result.Summary)
	}
}

func TestVisualizeTypeError(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				File:     "Test.lean",
				Line:     10,
				Column:   5,
				Severity: "error",
				Message:  "type mismatch: has type Nat but is expected to have type Int",
			},
			Category: lean.CategoryTypeError,
			Context: lean.DiagnosticContext{
				ExpectedType: "Int",
				ActualType:   "Nat",
				FullMessage:  "type mismatch: has type Nat but is expected to have type Int",
			},
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "type error") {
		t.Errorf("summary should mention type error: %s", result.Summary)
	}
	if !strings.Contains(result.Suggestion, "type") {
		t.Errorf("suggestion should mention type: %s", result.Suggestion)
	}
	if result.RawDiagnostic == "" {
		t.Error("expected raw diagnostic to be preserved")
	}
}

func TestVisualizeUnknownIdentifier(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				File:     "Test.lean",
				Line:     15,
				Column:   10,
				Severity: "error",
				Message:  "unknown identifier 'foo'",
			},
			Category: lean.CategoryUnknownIdent,
			Context: lean.DiagnosticContext{
				Identifier:  "foo",
				FullMessage: "unknown identifier 'foo'",
			},
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "unknown identifier") {
		t.Errorf("summary should mention unknown identifier: %s", result.Summary)
	}
	if !strings.Contains(result.Suggestion, "foo") {
		t.Errorf("suggestion should mention the identifier: %s", result.Suggestion)
	}
}

func TestVisualizeTacticFailed(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				File:     "Test.lean",
				Line:     20,
				Column:   3,
				Severity: "error",
				Message:  "tactic 'simp' failed, counterexample: x = 0 violates x > 0",
			},
			Category: lean.CategoryTacticFailed,
			Context: lean.DiagnosticContext{
				TacticName:  "simp",
				FullMessage: "tactic 'simp' failed, counterexample: x = 0 violates x > 0",
			},
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "tactic failure") {
		t.Errorf("summary should mention tactic failure: %s", result.Summary)
	}
	if !strings.Contains(result.Suggestion, "simp") {
		t.Errorf("suggestion should mention the tactic: %s", result.Suggestion)
	}

	// Check counterexample extraction
	if len(result.Counterexamples) == 0 {
		t.Error("expected counterexamples to be extracted")
	} else {
		found := false
		for _, ce := range result.Counterexamples {
			if ce.Variable == "x" && ce.Value == "0" {
				found = true
				if ce.Constraint == "" {
					t.Log("constraint extraction might need improvement")
				}
				break
			}
		}
		if !found {
			t.Error("expected counterexample x = 0 to be found")
		}
	}
}

func TestVisualizeGoalNotProved(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				File:     "Test.lean",
				Line:     25,
				Column:   1,
				Severity: "error",
				Message:  "unsolved goals: case n => n + 1",
			},
			Category: lean.CategoryGoalNotProved,
			Context: lean.DiagnosticContext{
				GoalState:   "n + 1 > n",
				FullMessage: "unsolved goals: case n => n + 1",
			},
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "unproved goal") {
		t.Errorf("summary should mention unproved goal: %s", result.Summary)
	}
	if !strings.Contains(result.Suggestion, "proof") || !strings.Contains(result.Suggestion, "incomplete") {
		t.Errorf("suggestion should mention incomplete proof: %s", result.Suggestion)
	}
}

func TestVisualizeMultipleErrors(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "type mismatch",
			},
			Category: lean.CategoryTypeError,
		},
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "unknown identifier 'bar'",
			},
			Category: lean.CategoryUnknownIdent,
		},
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "syntax error",
			},
			Category: lean.CategorySyntaxError,
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}

	// Should mention multiple error types
	if !strings.Contains(result.Summary, "type error") {
		t.Errorf("summary should mention type error: %s", result.Summary)
	}
	if !strings.Contains(result.Summary, "unknown identifier") {
		t.Errorf("summary should mention unknown identifier: %s", result.Summary)
	}
	if !strings.Contains(result.Summary, "syntax error") {
		t.Errorf("summary should mention syntax error: %s", result.Summary)
	}
}

func TestVisualizeIgnoresWarnings(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				Severity: "warning",
				Message:  "unused variable",
			},
			Category: lean.CategoryOther,
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	// Warnings should not contribute to error count
	if strings.Contains(result.Summary, "error") && !strings.Contains(result.Summary, "No") {
		t.Errorf("summary should not count warnings as errors: %s", result.Summary)
	}
}

func TestParseCounterexample(t *testing.T) {
	tests := []struct {
		name     string
		msg      string
		wantVar  string
		wantVal  string
		wantNil  bool
	}{
		{
			name:    "counterexample pattern",
			msg:     "counterexample: x = 5",
			wantVar: "x",
			wantVal: "5",
		},
		{
			name:    "witness pattern",
			msg:     "witness: y := 10",
			wantVar: "y",
			wantVal: "10",
		},
		{
			name:    "example violates pattern",
			msg:     "example: z = 0 violates z > 0",
			wantVar: "z",
			wantVal: "0",
		},
		{
			name:    "found which pattern",
			msg:     "found n = 42 which fails the invariant",
			wantVar: "n",
			wantVal: "42",
		},
		{
			name:    "case pattern",
			msg:     "case k => 100",
			wantVar: "k",
			wantVal: "100",
		},
		{
			name:    "no counterexample",
			msg:     "proof completed successfully",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ce := parseCounterexample(tt.msg)
			if tt.wantNil {
				if ce != nil {
					t.Errorf("expected nil, got %+v", ce)
				}
				return
			}
			if ce == nil {
				t.Fatal("expected counterexample, got nil")
			}
			if ce.Variable != tt.wantVar {
				t.Errorf("variable: got %s, want %s", ce.Variable, tt.wantVar)
			}
			if ce.Value != tt.wantVal {
				t.Errorf("value: got %s, want %s", ce.Value, tt.wantVal)
			}
		})
	}
}

func TestSuggestFix(t *testing.T) {
	tests := []struct {
		errType        string
		wantContains   string
	}{
		{
			errType:      "type_error",
			wantContains: "type",
		},
		{
			errType:      "unknown_identifier",
			wantContains: "identifier",
		},
		{
			errType:      "tactic_failed",
			wantContains: "tactic",
		},
		{
			errType:      "goal_not_proved",
			wantContains: "proof",
		},
		{
			errType:      "syntax_error",
			wantContains: "syntax",
		},
		{
			errType:      "timeout",
			wantContains: "long",
		},
		{
			errType:      "other",
			wantContains: "Review",
		},
		{
			errType:      "unknown_category",
			wantContains: "Review",
		},
	}

	for _, tt := range tests {
		t.Run(tt.errType, func(t *testing.T) {
			suggestion := suggestFix(tt.errType)
			if !strings.Contains(strings.ToLower(suggestion), strings.ToLower(tt.wantContains)) {
				t.Errorf("suggestion for %s should contain %q: got %q",
					tt.errType, tt.wantContains, suggestion)
			}
		})
	}
}

func TestFormatText(t *testing.T) {
	result := &VisualizationResult{
		Summary: "Proof failed: 1 type error(s)",
		Counterexamples: []Counterexample{
			{
				Variable:   "x",
				Value:      "0",
				Type:       "Nat",
				Constraint: "x > 0",
			},
		},
		Suggestion:    "Check type annotations",
		RawDiagnostic: "type mismatch at line 10",
	}

	output := FormatText(result)

	// Check structure
	if !strings.Contains(output, "=== Proof Diagnostic Summary ===") {
		t.Error("missing header")
	}
	if !strings.Contains(output, "Proof failed: 1 type error(s)") {
		t.Error("missing summary")
	}
	if !strings.Contains(output, "Counterexamples:") {
		t.Error("missing counterexamples section")
	}
	if !strings.Contains(output, "x = 0") {
		t.Error("missing counterexample value")
	}
	if !strings.Contains(output, "type: Nat") {
		t.Error("missing type info")
	}
	if !strings.Contains(output, "Violated: x > 0") {
		t.Error("missing constraint")
	}
	if !strings.Contains(output, "Suggested Fix:") {
		t.Error("missing suggestion section")
	}
	if !strings.Contains(output, "Raw Diagnostic:") {
		t.Error("missing raw diagnostic section")
	}
}

func TestFormatTextNil(t *testing.T) {
	output := FormatText(nil)
	if output != "No visualization result" {
		t.Errorf("unexpected output for nil: %s", output)
	}
}

func TestFormatTextNoCounterexamples(t *testing.T) {
	result := &VisualizationResult{
		Summary:       "Proof failed",
		Suggestion:    "Fix the proof",
		RawDiagnostic: "error message",
	}

	output := FormatText(result)

	// Should not have counterexamples section
	if strings.Contains(output, "Counterexamples:") {
		t.Error("should not have counterexamples section when empty")
	}
}

func TestFormatMarkdown(t *testing.T) {
	result := &VisualizationResult{
		Summary: "Proof failed: 1 type error(s)",
		Counterexamples: []Counterexample{
			{
				Variable:   "x",
				Value:      "0",
				Type:       "Nat",
				Constraint: "x > 0",
			},
		},
		Suggestion:    "Check type annotations",
		RawDiagnostic: "type mismatch at line 10",
	}

	output := FormatMarkdown(result)

	// Check markdown structure
	if !strings.Contains(output, "# Proof Diagnostic Summary") {
		t.Error("missing markdown header")
	}
	if !strings.Contains(output, "**Proof failed: 1 type error(s)**") {
		t.Error("missing bold summary")
	}
	if !strings.Contains(output, "## Counterexamples") {
		t.Error("missing counterexamples heading")
	}
	if !strings.Contains(output, "| Variable | Value | Type | Violated Constraint |") {
		t.Error("missing table header")
	}
	if !strings.Contains(output, "| `x` | `0` | Nat | x > 0 |") {
		t.Error("missing table row")
	}
	if !strings.Contains(output, "## Suggested Fix") {
		t.Error("missing suggestion heading")
	}
	if !strings.Contains(output, "> Check type annotations") {
		t.Error("missing blockquote suggestion")
	}
	if !strings.Contains(output, "## Raw Diagnostic") {
		t.Error("missing raw diagnostic heading")
	}
	if !strings.Contains(output, "```\ntype mismatch at line 10\n```") {
		t.Error("missing code block")
	}
}

func TestFormatMarkdownNil(t *testing.T) {
	output := FormatMarkdown(nil)
	if output != "*No visualization result*" {
		t.Errorf("unexpected output for nil: %s", output)
	}
}

func TestFormatMarkdownEmptyFields(t *testing.T) {
	result := &VisualizationResult{
		Summary: "No errors",
		Counterexamples: []Counterexample{
			{
				Variable: "x",
				Value:    "0",
				// Type and Constraint are empty
			},
		},
	}

	output := FormatMarkdown(result)

	// Should show dashes for empty fields
	if !strings.Contains(output, "| `x` | `0` | - | - |") {
		t.Errorf("empty fields should show dash: %s", output)
	}
}

func TestVisualizerExtractConstraint(t *testing.T) {
	v := NewVisualizer()

	tests := []struct {
		msg        string
		variable   string
		wantResult string
	}{
		{
			msg:        "x = 0 violates x > 0",
			variable:   "x",
			wantResult: "x > 0",
		},
		{
			msg:        "fails precondition P(x)",
			variable:   "x",
			wantResult: "precondition P(x)",
		},
		{
			msg:        "expected value >= 0 but got negative",
			variable:   "value",
			wantResult: "value >= 0 but got negative",
		},
		{
			msg:        "no constraint mentioned",
			variable:   "x",
			wantResult: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			result := v.extractConstraint(tt.msg, tt.variable)
			if result != tt.wantResult {
				t.Errorf("extractConstraint(%q, %q) = %q, want %q",
					tt.msg, tt.variable, result, tt.wantResult)
			}
		})
	}
}

func TestVisualizeTimeout(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "deterministic timeout",
			},
			Category: lean.CategoryTimeout,
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "timeout") {
		t.Errorf("summary should mention timeout: %s", result.Summary)
	}
	if !strings.Contains(strings.ToLower(result.Suggestion), "long") {
		t.Errorf("suggestion should mention taking long: %s", result.Suggestion)
	}
}

func TestVisualizeSyntaxError(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "unexpected token",
			},
			Category: lean.CategorySyntaxError,
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "syntax error") {
		t.Errorf("summary should mention syntax error: %s", result.Summary)
	}
	if !strings.Contains(strings.ToLower(result.Suggestion), "syntax") {
		t.Errorf("suggestion should mention syntax: %s", result.Suggestion)
	}
}

func TestVisualizeOtherError(t *testing.T) {
	v := NewVisualizer()

	diagnostics := []lean.EnhancedDiagnostic{
		{
			Diagnostic: lean.Diagnostic{
				Severity: "error",
				Message:  "some other error",
			},
			Category: lean.CategoryOther,
		},
	}

	result := v.Visualize(diagnostics)

	if result == nil {
		t.Fatal("Visualize returned nil")
	}
	if !strings.Contains(result.Summary, "other error") {
		t.Errorf("summary should mention other error: %s", result.Summary)
	}
}
