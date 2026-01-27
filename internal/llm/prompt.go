// Package llm provides LLM integration for neuro-symbolic candidate generation.
package llm

import (
	"bytes"
	"encoding/json"
	"strings"
	"text/template"
)

// PromptTemplate defines a reusable prompt template.
type PromptTemplate struct {
	Name        string
	Description string
	System      string
	User        string
	Examples    []Example
}

// Example provides a few-shot example for the prompt.
type Example struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// PromptContext provides context for template rendering.
type PromptContext struct {
	// Spec information
	SpecName  string `json:"spec_name"`
	StateType string `json:"state_type"`
	Invariant string `json:"invariant"`
	Goal      string `json:"goal"`
	Step      string `json:"step"`
	Metric    string `json:"metric"`

	// Current candidate
	CurrentTransform string `json:"current_transform"`

	// Error information (for repair)
	ErrorMessage  string   `json:"error_message,omitempty"`
	ErrorCategory string   `json:"error_category,omitempty"`
	Suggestions   []string `json:"suggestions,omitempty"`

	// History
	PreviousCandidates []string `json:"previous_candidates,omitempty"`
	SuccessfulProofs   []string `json:"successful_proofs,omitempty"`

	// Additional context
	Domain      string                 `json:"domain,omitempty"`
	Constraints []string               `json:"constraints,omitempty"`
	Hints       []string               `json:"hints,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

// Render renders the template with the given context.
func (pt *PromptTemplate) Render(ctx *PromptContext) (system, user string, err error) {
	// Render system prompt
	systemTmpl, err := template.New("system").Parse(pt.System)
	if err != nil {
		return "", "", err
	}
	var systemBuf bytes.Buffer
	if err := systemTmpl.Execute(&systemBuf, ctx); err != nil {
		return "", "", err
	}

	// Render user prompt
	userTmpl, err := template.New("user").Parse(pt.User)
	if err != nil {
		return "", "", err
	}
	var userBuf bytes.Buffer
	if err := userTmpl.Execute(&userBuf, ctx); err != nil {
		return "", "", err
	}

	// Add examples to user prompt if present
	userContent := userBuf.String()
	if len(pt.Examples) > 0 {
		var exampleStr strings.Builder
		exampleStr.WriteString("\n\nExamples:\n")
		for i, ex := range pt.Examples {
			exampleStr.WriteString("---\n")
			exampleStr.WriteString("Input: ")
			exampleStr.WriteString(ex.Input)
			exampleStr.WriteString("\nOutput: ")
			exampleStr.WriteString(ex.Output)
			if i < len(pt.Examples)-1 {
				exampleStr.WriteString("\n")
			}
		}
		userContent += exampleStr.String()
	}

	return systemBuf.String(), userContent, nil
}

// --- Built-in Templates ---

// CandidateGenerationTemplate generates new candidate transformations.
var CandidateGenerationTemplate = &PromptTemplate{
	Name:        "candidate_generation",
	Description: "Generate candidate transformation functions for a specification",
	System: `You are an expert in formal verification and program synthesis. Your task is to generate candidate transformation functions that satisfy given specifications.

You work with a specification DSL where:
- State type defines the domain (e.g., Nat for natural numbers)
- Invariant (inv) must be preserved by the transformation
- Goal defines when we're done
- Step defines valid transitions
- Metric measures progress (should decrease toward goal)

Output ONLY valid JSON expressions using this IR format:
- Variables: {"var": "s"} for state variable
- Numbers: {"nat": 0}, {"nat": 1}, etc.
- Operations: {"add": [a, b]}, {"sub": [a, b]}, {"mul": [a, b]}, {"pred": x}, {"succ": x}
- Comparisons: {"eq": [a, b]}, {"lt": [a, b]}, {"le": [a, b]}, {"gt": [a, b]}, {"ge": [a, b]}
- Logic: {"and": [...]}, {"or": [...]}, {"not": x}
- Conditional: {"if": [condition, then, else]}

Think step by step about what transformation would:
1. Preserve the invariant
2. Make progress toward the goal (decrease the metric)
3. Respect the step relation`,

	User: `Generate a candidate transformation for this specification:

Specification: {{.SpecName}}
State Type: {{.StateType}}
Invariant: {{.Invariant}}
Goal: {{.Goal}}
Step Relation: {{.Step}}
Metric: {{.Metric}}

{{if .CurrentTransform}}Current candidate (to improve): {{.CurrentTransform}}{{end}}
{{if .PreviousCandidates}}Previously tried (avoid these): {{range .PreviousCandidates}}
- {{.}}{{end}}{{end}}
{{if .Hints}}Hints: {{range .Hints}}
- {{.}}{{end}}{{end}}

Respond with ONLY the JSON expression for the transform function, no explanation.`,

	Examples: []Example{
		{
			Input:  "Spec: countdown, State: Nat, Goal: s = 0, Metric: s",
			Output: `{"pred": {"var": "s"}}`,
		},
		{
			Input:  "Spec: halving, State: Nat, Goal: s <= 1, Metric: s",
			Output: `{"if": [{"gt": [{"var": "s"}, {"nat": 1}]}, {"div": [{"var": "s"}, {"nat": 2}]}, {"var": "s"}]}`,
		},
	},
}

// ProofRepairTemplate repairs failed proof attempts.
var ProofRepairTemplate = &PromptTemplate{
	Name:        "proof_repair",
	Description: "Repair a candidate transformation that failed verification",
	System: `You are an expert in formal verification and proof repair. Your task is to fix candidate transformations that failed to verify.

Analyze the error message and suggest a corrected transformation that will pass verification.

Common issues and fixes:
- "type mismatch": Check that operations return the correct type
- "tactic failed": The transformation may not preserve invariants
- "unsolved goals": The transformation doesn't make progress toward the goal
- "timeout": Simplify the expression to make proof easier

Output ONLY the corrected JSON expression, no explanation.`,

	User: `The following candidate transformation failed verification:

Specification: {{.SpecName}}
State Type: {{.StateType}}
Invariant: {{.Invariant}}
Goal: {{.Goal}}
Metric: {{.Metric}}

Failed Transform: {{.CurrentTransform}}

Error: {{.ErrorMessage}}
{{if .ErrorCategory}}Error Category: {{.ErrorCategory}}{{end}}
{{if .Suggestions}}Suggested fixes:{{range .Suggestions}}
- {{.}}{{end}}{{end}}

Provide the corrected transformation as JSON only.`,
}

// ExplanationTemplate explains a transformation or proof.
var ExplanationTemplate = &PromptTemplate{
	Name:        "explanation",
	Description: "Explain why a transformation satisfies a specification",
	System: `You are an expert in formal verification. Explain proof obligations and why transformations satisfy specifications.

Be concise but thorough. Focus on:
1. Why the invariant is preserved
2. Why progress is made toward the goal
3. Why the metric decreases`,

	User: `Explain why this transformation satisfies the specification:

Specification: {{.SpecName}}
State Type: {{.StateType}}
Invariant: {{.Invariant}}
Goal: {{.Goal}}
Step: {{.Step}}
Metric: {{.Metric}}

Transformation: {{.CurrentTransform}}

Provide a brief explanation of why this transformation:
1. Preserves the invariant
2. Makes progress toward the goal
3. Decreases the metric`,
}

// VariantGenerationTemplate generates variants of a working transformation.
var VariantGenerationTemplate = &PromptTemplate{
	Name:        "variant_generation",
	Description: "Generate alternative transformations that might be more efficient",
	System: `You are an expert in program optimization. Generate alternative transformations that are semantically equivalent but potentially more efficient or simpler.

Consider:
- Reducing the number of operations
- Using more efficient operations (e.g., bit shifts instead of division)
- Simplifying conditional logic
- Exploiting mathematical properties

Output valid JSON expressions only.`,

	User: `Generate {{if .Extra.count}}{{.Extra.count}}{{else}}3{{end}} alternative transformations for:

Specification: {{.SpecName}}
State Type: {{.StateType}}
Goal: {{.Goal}}

Current (working) transformation: {{.CurrentTransform}}

Generate alternatives that:
1. Are functionally equivalent
2. May be faster to verify
3. May be simpler

Output each alternative on a separate line, JSON only.`,
}

// LemmaGenerationTemplate generates helper lemmas.
var LemmaGenerationTemplate = &PromptTemplate{
	Name:        "lemma_generation",
	Description: "Generate helper lemmas that might assist proof",
	System: `You are an expert in theorem proving. Generate helper lemmas that could assist in proving properties about transformations.

Focus on lemmas about:
- Arithmetic properties (e.g., pred_le, add_comm)
- Invariant preservation
- Metric decrease conditions

Output lemmas in a simple format: "name: statement"`,

	User: `Suggest helper lemmas for proving this specification:

State Type: {{.StateType}}
Invariant: {{.Invariant}}
Goal: {{.Goal}}
Metric: {{.Metric}}

Transform: {{.CurrentTransform}}

{{if .ErrorMessage}}The proof is stuck with error: {{.ErrorMessage}}{{end}}

Suggest 2-3 lemmas that might help, format: "lemma_name: statement"`,
}

// PromptLibrary manages a collection of prompt templates.
type PromptLibrary struct {
	templates map[string]*PromptTemplate
}

// NewPromptLibrary creates a library with built-in templates.
func NewPromptLibrary() *PromptLibrary {
	lib := &PromptLibrary{
		templates: make(map[string]*PromptTemplate),
	}

	// Register built-in templates
	lib.Register(CandidateGenerationTemplate)
	lib.Register(ProofRepairTemplate)
	lib.Register(ExplanationTemplate)
	lib.Register(VariantGenerationTemplate)
	lib.Register(LemmaGenerationTemplate)

	return lib
}

// Register adds a template to the library.
func (lib *PromptLibrary) Register(tmpl *PromptTemplate) {
	lib.templates[tmpl.Name] = tmpl
}

// Get retrieves a template by name.
func (lib *PromptLibrary) Get(name string) *PromptTemplate {
	return lib.templates[name]
}

// List returns all template names.
func (lib *PromptLibrary) List() []string {
	names := make([]string, 0, len(lib.templates))
	for name := range lib.templates {
		names = append(names, name)
	}
	return names
}

// BuildPrompt builds a complete prompt from template and context.
func (lib *PromptLibrary) BuildPrompt(templateName string, ctx *PromptContext) ([]Message, error) {
	tmpl := lib.Get(templateName)
	if tmpl == nil {
		return nil, &TemplateNotFoundError{Name: templateName}
	}

	system, user, err := tmpl.Render(ctx)
	if err != nil {
		return nil, err
	}

	return []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}, nil
}

// TemplateNotFoundError indicates a template was not found.
type TemplateNotFoundError struct {
	Name string
}

func (e *TemplateNotFoundError) Error() string {
	return "template not found: " + e.Name
}

// ContextFromSpec creates a PromptContext from specification JSON.
func ContextFromSpec(specJSON json.RawMessage) (*PromptContext, error) {
	var spec struct {
		Name   string          `json:"name"`
		State  string          `json:"state"`
		Inv    json.RawMessage `json:"inv"`
		Goal   json.RawMessage `json:"goal"`
		Step   json.RawMessage `json:"step"`
		Metric json.RawMessage `json:"metric"`
	}

	if err := json.Unmarshal(specJSON, &spec); err != nil {
		return nil, err
	}

	return &PromptContext{
		SpecName:  spec.Name,
		StateType: spec.State,
		Invariant: string(spec.Inv),
		Goal:      string(spec.Goal),
		Step:      string(spec.Step),
		Metric:    string(spec.Metric),
	}, nil
}
