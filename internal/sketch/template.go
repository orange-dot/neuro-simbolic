// Package sketch provides proof sketch templates for common patterns.
package sketch

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// Template represents a proof sketch template with placeholders.
type Template struct {
	// Name is the unique identifier for this template.
	Name string

	// Pattern is the pattern to match (e.g., "induction_nat", "cases_bool").
	Pattern string

	// Sketch is the Lean 4 proof sketch with placeholders.
	Sketch string

	// Placeholders is the list of placeholder names in the sketch.
	Placeholders []string
}

// TemplateResult represents a matched template with filled placeholders.
type TemplateResult struct {
	// Name is the template name.
	Name string

	// FilledSketch is the sketch with placeholders filled in.
	FilledSketch string

	// Confidence is the confidence score for this match (0.0 to 1.0).
	Confidence float64
}

// Registry manages proof sketch templates.
type Registry struct {
	templates map[string]*Template
}

// NewRegistry creates a new registry with default templates.
func NewRegistry() *Registry {
	r := &Registry{
		templates: make(map[string]*Template),
	}
	r.loadDefaultTemplates()
	return r
}

// loadDefaultTemplates populates the registry with built-in templates.
func (r *Registry) loadDefaultTemplates() {
	// Natural number induction template
	r.templates["induction_nat"] = &Template{
		Name:         "induction_nat",
		Pattern:      "induction_nat",
		Sketch:       "induction n with\n| zero => {{zero_case}}\n| succ n ih => {{succ_case}}",
		Placeholders: []string{"zero_case", "succ_case"},
	}

	// Boolean case analysis template
	r.templates["cases_bool"] = &Template{
		Name:         "cases_bool",
		Pattern:      "cases_bool",
		Sketch:       "cases b with\n| true => {{true_case}}\n| false => {{false_case}}",
		Placeholders: []string{"true_case", "false_case"},
	}

	// Direct simplification template
	r.templates["direct_simp"] = &Template{
		Name:         "direct_simp",
		Pattern:      "direct_simp",
		Sketch:       "simp [{{lemmas}}]",
		Placeholders: []string{"lemmas"},
	}

	// Omega arithmetic solver template
	r.templates["omega_arith"] = &Template{
		Name:         "omega_arith",
		Pattern:      "omega_arith",
		Sketch:       "omega",
		Placeholders: []string{},
	}

	// Decidable finite type template
	r.templates["decide_finite"] = &Template{
		Name:         "decide_finite",
		Pattern:      "decide_finite",
		Sketch:       "decide",
		Placeholders: []string{},
	}

	// List induction template
	r.templates["induction_list"] = &Template{
		Name:         "induction_list",
		Pattern:      "induction_list",
		Sketch:       "induction xs with\n| nil => {{nil_case}}\n| cons x xs ih => {{cons_case}}",
		Placeholders: []string{"nil_case", "cons_case"},
	}

	// Reflexivity template
	r.templates["rfl"] = &Template{
		Name:         "rfl",
		Pattern:      "rfl",
		Sketch:       "rfl",
		Placeholders: []string{},
	}

	// Exists introduction template
	r.templates["exists_intro"] = &Template{
		Name:         "exists_intro",
		Pattern:      "exists_intro",
		Sketch:       "exists {{witness}}\n{{proof}}",
		Placeholders: []string{"witness", "proof"},
	}

	// Pair/Product type template
	r.templates["induction_pair"] = &Template{
		Name:         "induction_pair",
		Pattern:      "induction_pair",
		Sketch:       "match p with\n| (a, b) => {{case}}",
		Placeholders: []string{"case"},
	}

	// Boolean case analysis template (decidable)
	r.templates["cases_bool_decide"] = &Template{
		Name:         "cases_bool_decide",
		Pattern:      "cases_bool_decide",
		Sketch:       "decide",
		Placeholders: []string{},
	}
}

// Register adds a new template to the registry.
func (r *Registry) Register(t *Template) {
	r.templates[t.Name] = t
}

// Get retrieves a template by name.
func (r *Registry) Get(name string) *Template {
	return r.templates[name]
}

// All returns all registered templates.
func (r *Registry) All() []*Template {
	result := make([]*Template, 0, len(r.templates))
	for _, t := range r.templates {
		result = append(result, t)
	}
	return result
}

// Match analyzes a spec and returns applicable templates ordered by confidence.
func (r *Registry) Match(specContent *knowledge.SpecContent) []*TemplateResult {
	if specContent == nil {
		return nil
	}

	var results []*TemplateResult

	// Extract goal information for pattern matching
	goalStr := extractGoalString(specContent)
	stateStr := specContent.State

	// Check each template for applicability
	for _, t := range r.templates {
		confidence, placeholderValues := r.matchTemplate(t, goalStr, stateStr, specContent)
		if confidence > 0 {
			filledSketch := fillPlaceholders(t.Sketch, placeholderValues)
			results = append(results, &TemplateResult{
				Name:         t.Name,
				FilledSketch: filledSketch,
				Confidence:   confidence,
			})
		}
	}

	// Sort by confidence descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Confidence > results[j].Confidence
	})

	return results
}

// matchTemplate checks if a template matches the spec and returns confidence and placeholder values.
func (r *Registry) matchTemplate(t *Template, goalStr, stateStr string, spec *knowledge.SpecContent) (float64, map[string]string) {
	placeholders := make(map[string]string)

	// Initialize placeholders with default "sorry" values
	for _, ph := range t.Placeholders {
		placeholders[ph] = "sorry"
	}

	switch t.Pattern {
	case "induction_nat":
		if containsNatPattern(goalStr) || containsNatPattern(stateStr) {
			return 0.8, placeholders
		}
		if containsForallNat(goalStr) {
			return 0.9, placeholders
		}

	case "cases_bool":
		if containsBoolPattern(goalStr) || containsBoolPattern(stateStr) {
			return 0.75, placeholders
		}

	case "direct_simp":
		if containsSimpPattern(goalStr) {
			placeholders["lemmas"] = extractLemmaHints(spec)
			return 0.6, placeholders
		}

	case "omega_arith":
		if containsArithmeticPattern(goalStr) {
			return 0.85, placeholders
		}

	case "decide_finite":
		if containsDecidablePattern(goalStr) {
			return 0.7, placeholders
		}

	case "induction_list":
		if containsListPattern(goalStr) || containsListPattern(stateStr) {
			return 0.8, placeholders
		}

	case "rfl":
		if containsReflexivePattern(goalStr) {
			return 0.95, placeholders
		}

	case "exists_intro":
		if containsExistsPattern(goalStr) {
			placeholders["witness"] = "_"
			placeholders["proof"] = "sorry"
			return 0.65, placeholders
		}

	case "induction_pair":
		if containsPairPattern(goalStr) || containsPairPattern(stateStr) {
			return 0.8, placeholders
		}

	case "cases_bool_decide":
		// High confidence for Bool state with decidable propositions
		if stateStr == "Bool" {
			return 0.9, placeholders
		}
		if containsBoolPattern(goalStr) && !containsNatPattern(stateStr) {
			return 0.85, placeholders
		}
	}

	return 0, placeholders
}

// Helper functions for pattern detection

func extractGoalString(spec *knowledge.SpecContent) string {
	if spec.Goal == nil {
		return ""
	}

	// Try to unmarshal as string first
	var goalStr string
	if err := json.Unmarshal(spec.Goal, &goalStr); err == nil {
		return goalStr
	}

	// Try to unmarshal as map and extract relevant fields
	var goalMap map[string]interface{}
	if err := json.Unmarshal(spec.Goal, &goalMap); err == nil {
		if expr, ok := goalMap["expr"].(string); ok {
			return expr
		}
		if typ, ok := goalMap["type"].(string); ok {
			return typ
		}
	}

	// Return raw JSON as string for pattern matching
	return string(spec.Goal)
}

func containsNatPattern(s string) bool {
	s = strings.ToLower(s)
	natPatterns := []string{"nat", "natural", "n : Nat", "n:Nat", "succ", "zero"}
	for _, p := range natPatterns {
		if strings.Contains(s, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

func containsForallNat(s string) bool {
	forallNatRegex := regexp.MustCompile(`(?i)(forall|\\u2200|\x{2200})\s*\w+\s*:\s*nat`)
	return forallNatRegex.MatchString(s)
}

func containsBoolPattern(s string) bool {
	s = strings.ToLower(s)
	boolPatterns := []string{"bool", "true", "false", "b : Bool", "b:Bool"}
	for _, p := range boolPatterns {
		if strings.Contains(s, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

func containsSimpPattern(s string) bool {
	// Match equations or identities that might be solved by simp
	s = strings.ToLower(s)
	return strings.Contains(s, "=") || strings.Contains(s, "simp")
}

func containsArithmeticPattern(s string) bool {
	// Match arithmetic expressions with +, -, *, /, <, >, <=, >=
	arithRegex := regexp.MustCompile(`[+\-*/]|\b(add|sub|mul|div)\b|[<>]=?|\b\d+\b`)
	return arithRegex.MatchString(s)
}

func containsDecidablePattern(s string) bool {
	s = strings.ToLower(s)
	decidablePatterns := []string{"decidable", "fin ", "fin(", "unit", "empty", "bool"}
	for _, p := range decidablePatterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func containsListPattern(s string) bool {
	s = strings.ToLower(s)
	listPatterns := []string{"list", "[]", "nil", "cons", "xs", "ys"}
	for _, p := range listPatterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func containsReflexivePattern(s string) bool {
	// Match simple equalities like "x = x" or definitional equalities
	// Go's regexp doesn't support backreferences, so we use a different approach
	eqRegex := regexp.MustCompile(`(\w+)\s*=\s*(\w+)`)
	matches := eqRegex.FindStringSubmatch(s)
	if len(matches) >= 3 {
		// Check if both sides of equality are the same
		return matches[1] == matches[2]
	}
	return false
}

func containsExistsPattern(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "exists") || strings.Contains(s, "\u2203")
}

func containsPairPattern(s string) bool {
	s = strings.ToLower(s)
	pairPatterns := []string{"×", "prod", "pair", "fst", "snd", "swap", "(a, b)", "nat × nat"}
	for _, p := range pairPatterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func extractLemmaHints(spec *knowledge.SpecContent) string {
	// Try to extract lemma hints from metadata
	if spec.Inv != nil {
		var inv map[string]interface{}
		if err := json.Unmarshal(spec.Inv, &inv); err == nil {
			if lemmas, ok := inv["lemmas"].([]interface{}); ok {
				var lemmaNames []string
				for _, l := range lemmas {
					if name, ok := l.(string); ok {
						lemmaNames = append(lemmaNames, name)
					}
				}
				if len(lemmaNames) > 0 {
					return strings.Join(lemmaNames, ", ")
				}
			}
		}
	}
	return "*"
}

func fillPlaceholders(sketch string, values map[string]string) string {
	result := sketch
	for name, value := range values {
		placeholder := "{{" + name + "}}"
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

// FillTemplate fills a template's placeholders with provided values.
func (t *Template) FillTemplate(values map[string]string) string {
	return fillPlaceholders(t.Sketch, values)
}

// Clone creates a deep copy of the template.
func (t *Template) Clone() *Template {
	placeholders := make([]string, len(t.Placeholders))
	copy(placeholders, t.Placeholders)
	return &Template{
		Name:         t.Name,
		Pattern:      t.Pattern,
		Sketch:       t.Sketch,
		Placeholders: placeholders,
	}
}
