package sketch

import (
	"encoding/json"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r == nil {
		t.Fatal("NewRegistry returned nil")
	}

	if r.templates == nil {
		t.Error("Registry templates map is nil")
	}

	// Check that default templates are loaded
	expectedTemplates := []string{
		"induction_nat",
		"cases_bool",
		"direct_simp",
		"omega_arith",
		"decide_finite",
		"induction_list",
		"rfl",
		"exists_intro",
	}

	for _, name := range expectedTemplates {
		if r.Get(name) == nil {
			t.Errorf("Expected template %q not found", name)
		}
	}
}

func TestRegistryGet(t *testing.T) {
	r := NewRegistry()

	tests := []struct {
		name     string
		exists   bool
		pattern  string
		hasPlaceholders bool
	}{
		{"induction_nat", true, "induction_nat", true},
		{"cases_bool", true, "cases_bool", true},
		{"omega_arith", true, "omega_arith", false},
		{"nonexistent", false, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl := r.Get(tt.name)
			if tt.exists {
				if tmpl == nil {
					t.Errorf("Expected template %q to exist", tt.name)
					return
				}
				if tmpl.Pattern != tt.pattern {
					t.Errorf("Expected pattern %q, got %q", tt.pattern, tmpl.Pattern)
				}
				if tt.hasPlaceholders && len(tmpl.Placeholders) == 0 {
					t.Error("Expected placeholders but got none")
				}
				if !tt.hasPlaceholders && len(tmpl.Placeholders) != 0 {
					t.Error("Expected no placeholders but got some")
				}
			} else {
				if tmpl != nil {
					t.Errorf("Expected template %q to not exist", tt.name)
				}
			}
		})
	}
}

func TestRegistryAll(t *testing.T) {
	r := NewRegistry()

	all := r.All()
	if len(all) < 5 {
		t.Errorf("Expected at least 5 templates, got %d", len(all))
	}

	// Verify all returned templates are valid
	for _, tmpl := range all {
		if tmpl.Name == "" {
			t.Error("Template with empty name found")
		}
		if tmpl.Sketch == "" {
			t.Errorf("Template %q has empty sketch", tmpl.Name)
		}
	}
}

func TestRegistryRegister(t *testing.T) {
	r := NewRegistry()

	customTemplate := &Template{
		Name:         "custom_template",
		Pattern:      "custom_pattern",
		Sketch:       "custom_tactic {{arg}}",
		Placeholders: []string{"arg"},
	}

	r.Register(customTemplate)

	retrieved := r.Get("custom_template")
	if retrieved == nil {
		t.Fatal("Custom template not found after registration")
	}

	if retrieved.Pattern != "custom_pattern" {
		t.Errorf("Expected pattern %q, got %q", "custom_pattern", retrieved.Pattern)
	}

	if retrieved.Sketch != "custom_tactic {{arg}}" {
		t.Errorf("Expected sketch %q, got %q", "custom_tactic {{arg}}", retrieved.Sketch)
	}
}

func TestMatchNatInduction(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		State: "n : Nat",
		Goal:  json.RawMessage(`"forall n : Nat, n + 0 = n"`),
	}

	results := r.Match(spec)

	if len(results) == 0 {
		t.Fatal("Expected at least one match for Nat induction")
	}

	// Check that induction_nat is among the results
	found := false
	for _, res := range results {
		if res.Name == "induction_nat" {
			found = true
			if res.Confidence < 0.5 {
				t.Errorf("Expected higher confidence for induction_nat, got %f", res.Confidence)
			}
			break
		}
	}

	if !found {
		t.Error("Expected induction_nat template to match")
	}
}

func TestMatchBoolCases(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		State: "b : Bool",
		Goal:  json.RawMessage(`"match b with | true => ... | false => ..."`),
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "cases_bool" {
			found = true
			if res.Confidence < 0.5 {
				t.Errorf("Expected higher confidence for cases_bool, got %f", res.Confidence)
			}
			break
		}
	}

	if !found {
		t.Error("Expected cases_bool template to match")
	}
}

func TestMatchOmega(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		Goal: json.RawMessage(`"x + 1 > x"`),
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "omega_arith" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected omega_arith template to match arithmetic goal")
	}
}

func TestMatchRfl(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		Goal: json.RawMessage(`"x = x"`),
	}

	results := r.Match(spec)

	if len(results) == 0 {
		t.Fatal("Expected at least one match for reflexivity")
	}

	// rfl should have highest confidence
	if results[0].Name != "rfl" {
		t.Errorf("Expected rfl to have highest confidence, got %s", results[0].Name)
	}

	if results[0].Confidence < 0.9 {
		t.Errorf("Expected high confidence for rfl, got %f", results[0].Confidence)
	}
}

func TestMatchNilSpec(t *testing.T) {
	r := NewRegistry()

	results := r.Match(nil)

	if results != nil {
		t.Errorf("Expected nil results for nil spec, got %v", results)
	}
}

func TestMatchOrdering(t *testing.T) {
	r := NewRegistry()

	// This spec should match multiple templates
	spec := &knowledge.SpecContent{
		State: "n : Nat",
		Goal:  json.RawMessage(`"n = n"`),
	}

	results := r.Match(spec)

	if len(results) < 2 {
		t.Fatalf("Expected multiple matches, got %d", len(results))
	}

	// Verify ordering by confidence (descending)
	for i := 0; i < len(results)-1; i++ {
		if results[i].Confidence < results[i+1].Confidence {
			t.Errorf("Results not ordered by confidence: %s (%f) < %s (%f)",
				results[i].Name, results[i].Confidence,
				results[i+1].Name, results[i+1].Confidence)
		}
	}
}

func TestPlaceholderFilling(t *testing.T) {
	r := NewRegistry()

	tmpl := r.Get("induction_nat")
	if tmpl == nil {
		t.Fatal("induction_nat template not found")
	}

	values := map[string]string{
		"zero_case": "rfl",
		"succ_case": "simp [ih]",
	}

	filled := tmpl.FillTemplate(values)

	expected := "induction n with\n| zero => rfl\n| succ n ih => simp [ih]"
	if filled != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, filled)
	}
}

func TestPlaceholderFillingPartial(t *testing.T) {
	r := NewRegistry()

	tmpl := r.Get("induction_nat")
	if tmpl == nil {
		t.Fatal("induction_nat template not found")
	}

	// Only fill one placeholder
	values := map[string]string{
		"zero_case": "rfl",
	}

	filled := tmpl.FillTemplate(values)

	// Unfilled placeholder should remain
	if filled != "induction n with\n| zero => rfl\n| succ n ih => {{succ_case}}" {
		t.Errorf("Unexpected filled sketch:\n%s", filled)
	}
}

func TestTemplateClone(t *testing.T) {
	r := NewRegistry()

	original := r.Get("induction_nat")
	if original == nil {
		t.Fatal("induction_nat template not found")
	}

	cloned := original.Clone()

	// Verify clone is equal
	if cloned.Name != original.Name {
		t.Error("Cloned name differs")
	}
	if cloned.Pattern != original.Pattern {
		t.Error("Cloned pattern differs")
	}
	if cloned.Sketch != original.Sketch {
		t.Error("Cloned sketch differs")
	}
	if len(cloned.Placeholders) != len(original.Placeholders) {
		t.Error("Cloned placeholders count differs")
	}

	// Verify clone is independent (modifying clone doesn't affect original)
	cloned.Name = "modified"
	if original.Name == "modified" {
		t.Error("Modifying clone affected original")
	}
}

func TestMatchList(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		State: "xs : List Nat",
		Goal:  json.RawMessage(`"length xs = 0 -> xs = nil"`),
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "induction_list" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected induction_list template to match")
	}
}

func TestMatchExists(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		Goal: json.RawMessage(`"exists x, x > 0"`),
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "exists_intro" {
			found = true
			// Check that placeholder values are set
			if res.FilledSketch == "" {
				t.Error("FilledSketch should not be empty")
			}
			break
		}
	}

	if !found {
		t.Error("Expected exists_intro template to match")
	}
}

func TestMatchDirectSimp(t *testing.T) {
	r := NewRegistry()

	// Create spec with lemma hints
	inv := map[string]interface{}{
		"lemmas": []interface{}{"add_comm", "add_assoc"},
	}
	invJSON, _ := json.Marshal(inv)

	spec := &knowledge.SpecContent{
		Goal: json.RawMessage(`"a + b = b + a"`),
		Inv:  invJSON,
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "direct_simp" {
			found = true
			// Check that lemmas are extracted
			if res.FilledSketch != "simp [add_comm, add_assoc]" {
				t.Errorf("Expected lemmas to be filled, got: %s", res.FilledSketch)
			}
			break
		}
	}

	if !found {
		t.Error("Expected direct_simp template to match")
	}
}

func TestGoalExtractionFromMap(t *testing.T) {
	r := NewRegistry()

	// Goal as a map with expr field
	goalMap := map[string]interface{}{
		"expr": "forall n : Nat, n + 0 = n",
		"type": "Prop",
	}
	goalJSON, _ := json.Marshal(goalMap)

	spec := &knowledge.SpecContent{
		Goal: goalJSON,
	}

	results := r.Match(spec)

	found := false
	for _, res := range results {
		if res.Name == "induction_nat" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected induction_nat template to match goal with expr field")
	}
}

func TestFilledSketchContainsTactic(t *testing.T) {
	r := NewRegistry()

	spec := &knowledge.SpecContent{
		Goal: json.RawMessage(`"x + 1 > x"`),
	}

	results := r.Match(spec)

	for _, res := range results {
		if res.Name == "omega_arith" {
			if res.FilledSketch != "omega" {
				t.Errorf("Expected omega tactic, got: %s", res.FilledSketch)
			}
			return
		}
	}

	t.Error("omega_arith not found in results")
}
