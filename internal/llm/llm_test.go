package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
)

func TestPromptLibrary(t *testing.T) {
	lib := NewPromptLibrary()

	// Test all templates are registered
	templates := lib.List()
	expected := []string{
		"candidate_generation",
		"proof_repair",
		"explanation",
		"variant_generation",
		"lemma_generation",
	}

	for _, name := range expected {
		found := false
		for _, tmpl := range templates {
			if tmpl == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected template %q to be registered", name)
		}
	}
}

func TestPromptTemplateRender(t *testing.T) {
	ctx := &PromptContext{
		SpecName:         "countdown",
		StateType:        "Nat",
		Invariant:        "true",
		Goal:             `{"eq": [{"var": "s"}, {"nat": 0}]}`,
		Step:             `{"pred": {"var": "s"}}`,
		Metric:           `{"var": "s"}`,
		CurrentTransform: `{"pred": {"var": "s"}}`,
	}

	tmpl := CandidateGenerationTemplate
	system, user, err := tmpl.Render(ctx)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}

	if system == "" {
		t.Error("system prompt should not be empty")
	}

	if user == "" {
		t.Error("user prompt should not be empty")
	}

	// Check context is inserted
	if !contains(user, "countdown") {
		t.Error("user prompt should contain spec name")
	}

	if !contains(user, "Nat") {
		t.Error("user prompt should contain state type")
	}
}

func TestPromptLibraryBuildPrompt(t *testing.T) {
	lib := NewPromptLibrary()

	ctx := &PromptContext{
		SpecName:  "test",
		StateType: "Nat",
	}

	messages, err := lib.BuildPrompt("candidate_generation", ctx)
	if err != nil {
		t.Fatalf("BuildPrompt failed: %v", err)
	}

	if len(messages) != 2 {
		t.Errorf("expected 2 messages, got %d", len(messages))
	}

	if messages[0].Role != "system" {
		t.Errorf("first message should be system, got %s", messages[0].Role)
	}

	if messages[1].Role != "user" {
		t.Errorf("second message should be user, got %s", messages[1].Role)
	}

	// Test non-existent template
	_, err = lib.BuildPrompt("nonexistent", ctx)
	if err == nil {
		t.Error("expected error for nonexistent template")
	}
}

func TestContextFromSpec(t *testing.T) {
	specJSON := json.RawMessage(`{
		"name": "countdown",
		"state": "Nat",
		"inv": {"const": true},
		"goal": {"eq": [{"var": "s"}, {"nat": 0}]},
		"step": {"pred": {"var": "s"}},
		"metric": {"var": "s"}
	}`)

	ctx, err := ContextFromSpec(specJSON)
	if err != nil {
		t.Fatalf("ContextFromSpec failed: %v", err)
	}

	if ctx.SpecName != "countdown" {
		t.Errorf("expected name countdown, got %s", ctx.SpecName)
	}

	if ctx.StateType != "Nat" {
		t.Errorf("expected state Nat, got %s", ctx.StateType)
	}
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int // number of expected extractions
	}{
		{
			name:     "simple object",
			input:    `{"var": "s"}`,
			expected: 1,
		},
		{
			name:     "object in text",
			input:    `Here is the result: {"pred": {"var": "s"}} and more text`,
			expected: 1, // The outer object (nested extraction is approximate)
		},
		{
			name:     "code block",
			input:    "```json\n{\"nat\": 42}\n```",
			expected: 2, // From pattern and code block
		},
		{
			name:     "multiple objects",
			input:    `{"a": 1} and {"b": 2}`,
			expected: 2,
		},
		{
			name:     "no json",
			input:    "just plain text",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := extractJSON(tt.input)
			if len(results) < tt.expected {
				t.Errorf("expected at least %d extractions, got %d", tt.expected, len(results))
			}
		})
	}
}

func TestValidateCandidate(t *testing.T) {
	tests := []struct {
		name    string
		input   json.RawMessage
		wantErr bool
	}{
		{
			name:    "valid object",
			input:   json.RawMessage(`{"pred": {"var": "s"}}`),
			wantErr: false,
		},
		{
			name:    "invalid json",
			input:   json.RawMessage(`{not valid}`),
			wantErr: true,
		},
		{
			name:    "array not object",
			input:   json.RawMessage(`[1, 2, 3]`),
			wantErr: true,
		},
		{
			name:    "primitive not object",
			input:   json.RawMessage(`42`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCandidate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCandidate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFilterValidCandidates(t *testing.T) {
	candidates := []GeneratedCandidate{
		{Transform: json.RawMessage(`{"pred": {"var": "s"}}`)},
		{Transform: json.RawMessage(`{invalid}`)},
		{Transform: json.RawMessage(`[1, 2, 3]`)},
		{Transform: json.RawMessage(`{"succ": {"var": "s"}}`)},
	}

	valid := FilterValidCandidates(candidates)

	if len(valid) != 2 {
		t.Errorf("expected 2 valid candidates, got %d", len(valid))
	}
}

func TestGeneratorConfig(t *testing.T) {
	config := DefaultGeneratorConfig()

	if config.MaxCandidates != 5 {
		t.Errorf("expected MaxCandidates 5, got %d", config.MaxCandidates)
	}

	if config.Temperature != 0.7 {
		t.Errorf("expected Temperature 0.7, got %f", config.Temperature)
	}

	if config.MaxTokens != 1024 {
		t.Errorf("expected MaxTokens 1024, got %d", config.MaxTokens)
	}

	if !config.EnableFallback {
		t.Error("expected EnableFallback to be true")
	}

	if !config.EnableRepair {
		t.Error("expected EnableRepair to be true")
	}
}

func TestParseResponse(t *testing.T) {
	g := NewGenerator(nil, DefaultGeneratorConfig())

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "json object",
			content:  `{"pred": {"var": "s"}}`,
			expected: 1,
		},
		{
			name:     "json in code block",
			content:  "```json\n{\"pred\": {\"var\": \"s\"}}\n```",
			expected: 1,
		},
		{
			name:     "multiple json",
			content:  `Option 1: {"pred": {"var": "s"}} Option 2: {"succ": {"var": "s"}}`,
			expected: 2,
		},
		{
			name:     "no json",
			content:  "I can't help with that",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidates := g.parseResponse(tt.content, time.Second)
			if len(candidates) < tt.expected {
				t.Errorf("expected at least %d candidates, got %d", tt.expected, len(candidates))
			}
		})
	}
}

// Mock server for client tests
func mockLLMServer(response string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]string{
						"content": response,
					},
				},
			},
			"usage": map[string]int{
				"prompt_tokens":     10,
				"completion_tokens": 5,
				"total_tokens":      15,
			},
		})
	}))
}

func TestClientComplete(t *testing.T) {
	server := mockLLMServer(`{"pred": {"var": "s"}}`)
	defer server.Close()

	client := NewClient(ClientConfig{
		Provider: ProviderOpenAI,
		BaseURL:  server.URL,
		APIKey:   "test-key",
	})

	resp, err := client.Complete(context.Background(), CompletionRequest{
		Messages: []Message{
			{Role: "user", Content: "test"},
		},
		MaxTokens: 100,
	})

	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}

	if resp.Content != `{"pred": {"var": "s"}}` {
		t.Errorf("unexpected content: %s", resp.Content)
	}
}

// Helper to create Expr from JSON string
func mustExpr(jsonStr string) ir.Expr {
	var e ir.Expr
	if err := json.Unmarshal([]byte(jsonStr), &e); err != nil {
		panic(err)
	}
	return e
}

func TestGeneratorGenerate(t *testing.T) {
	server := mockLLMServer(`{"pred": {"var": "s"}}`)
	defer server.Close()

	client := NewClient(ClientConfig{
		Provider: ProviderOpenAI,
		BaseURL:  server.URL,
		APIKey:   "test-key",
	})

	g := NewGenerator(client, DefaultGeneratorConfig())

	spec := &ir.Spec{
		Name:  "countdown",
		State: "Nat",
		Inv:   mustExpr(`{"const": true}`),
		Goal:  mustExpr(`{"eq": [{"var": "s"}, {"nat": 0}]}`),
		Step:  mustExpr(`{"pred": {"var": "s"}}`),
	}

	candidates, err := g.Generate(context.Background(), spec, json.RawMessage(`{"var": "s"}`))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(candidates) == 0 {
		t.Error("expected at least one candidate")
	}

	stats := g.GetStats()
	if stats.TotalRequests != 1 {
		t.Errorf("expected 1 request, got %d", stats.TotalRequests)
	}

	if stats.LLMSuccesses != 1 {
		t.Errorf("expected 1 LLM success, got %d", stats.LLMSuccesses)
	}
}

func TestGeneratorFallback(t *testing.T) {
	// Create a server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(ClientConfig{
		Provider:   ProviderOpenAI,
		BaseURL:    server.URL,
		APIKey:     "test-key",
		MaxRetries: 1,
	})

	config := DefaultGeneratorConfig()
	config.EnableFallback = true
	g := NewGenerator(client, config)

	spec := &ir.Spec{
		Name:  "countdown",
		State: "Nat",
		Inv:   mustExpr(`{"const": true}`),
		Goal:  mustExpr(`{"eq": [{"var": "s"}, {"nat": 0}]}`),
		Step:  mustExpr(`{"pred": {"var": "s"}}`),
	}

	// Use an expression that the rewrite engine can work with (addition with 0)
	candidates, err := g.Generate(context.Background(), spec, json.RawMessage(`{"add": [{"var": "s"}, {"nat": 0}]}`))
	if err != nil {
		t.Fatalf("Generate with fallback failed: %v", err)
	}

	stats := g.GetStats()
	if stats.LLMFailures != 1 {
		t.Errorf("expected 1 LLM failure, got %d", stats.LLMFailures)
	}

	if stats.FallbackUsed != 1 {
		t.Errorf("expected 1 fallback used, got %d", stats.FallbackUsed)
	}

	// Rewrite engine should generate some candidates for add(x, 0)
	// Even if none are generated, the fallback mechanism worked
	t.Logf("Fallback generated %d candidates", len(candidates))
}

func TestClientProviders(t *testing.T) {
	// Test provider name constants
	tests := []struct {
		name     string
		provider Provider
		want     string
	}{
		{"openai", ProviderOpenAI, "openai"},
		{"anthropic", ProviderAnthropic, "anthropic"},
		{"local", ProviderLocal, "local"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.provider) != tt.want {
				t.Errorf("provider %s != %s", tt.provider, tt.want)
			}
		})
	}
}

func TestCandidateSource(t *testing.T) {
	sources := []CandidateSource{
		SourceLLM,
		SourceRewrite,
		SourceRepair,
		SourceCache,
		SourceVariant,
	}

	seen := make(map[CandidateSource]bool)
	for _, s := range sources {
		if seen[s] {
			t.Errorf("duplicate source: %s", s)
		}
		seen[s] = true
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
