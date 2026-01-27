package transfer

import (
	"encoding/json"
	"testing"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

func TestComputeSpecDiff(t *testing.T) {
	t.Run("identical specs", func(t *testing.T) {
		spec := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le"}`),
			Goal:   json.RawMessage(`{"op":"lt"}`),
			Step:   json.RawMessage(`{"op":"add"}`),
			Metric: json.RawMessage(`{"op":"sub"}`),
		}

		diff := ComputeSpecDiff(spec, spec)

		if diff.StateChanged {
			t.Error("state should not be marked as changed")
		}
		if diff.InvChanged {
			t.Error("inv should not be marked as changed")
		}
		if diff.GoalChanged {
			t.Error("goal should not be marked as changed")
		}
		if diff.StepChanged {
			t.Error("step should not be marked as changed")
		}
		if diff.MetricChanged {
			t.Error("metric should not be marked as changed")
		}
		if len(diff.ChangedFields) != 0 {
			t.Errorf("expected no changed fields, got %v", diff.ChangedFields)
		}
		if diff.Magnitude != DiffTrivial {
			t.Errorf("expected DiffTrivial, got %s", diff.Magnitude)
		}
	})

	t.Run("state type changed (structural)", func(t *testing.T) {
		old := &knowledge.SpecContent{State: "Nat"}
		new := &knowledge.SpecContent{State: "Int"}

		diff := ComputeSpecDiff(old, new)

		if !diff.StateChanged {
			t.Error("state should be marked as changed")
		}
		if diff.Magnitude != DiffStructural {
			t.Errorf("expected DiffStructural, got %s", diff.Magnitude)
		}
	})

	t.Run("minor changes (single field)", func(t *testing.T) {
		old := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		new := &knowledge.SpecContent{
			State:  "Nat",
			Inv:    json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":99}]}`), // Just changed constant
			Goal:   json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:   json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
			Metric: json.RawMessage(`{"op":"sub","args":[{"lit":100},{"var":"x"}]}`),
		}

		diff := ComputeSpecDiff(old, new)

		if diff.StateChanged {
			t.Error("state should not be marked as changed")
		}
		if !diff.InvChanged {
			t.Error("inv should be marked as changed")
		}
		// Single field change with high similarity should be trivial or minor
		if diff.Magnitude == DiffStructural || diff.Magnitude == DiffMajor {
			t.Errorf("expected DiffTrivial or DiffMinor for small constant change, got %s", diff.Magnitude)
		}
	})

	t.Run("minor changes", func(t *testing.T) {
		old := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
		}

		new := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le","args":[{"var":"y"},{"lit":200}]}`),   // Changed var and constant
			Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"y"},{"lit":201}]}`),   // Changed var and constant
		}

		diff := ComputeSpecDiff(old, new)

		if diff.Magnitude == DiffStructural {
			t.Error("expected non-structural change")
		}
		if !diff.InvChanged {
			t.Error("inv should be marked as changed")
		}
		if !diff.GoalChanged {
			t.Error("goal should be marked as changed")
		}
	})

	t.Run("major changes", func(t *testing.T) {
		old := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le","args":[{"var":"x"},{"lit":100}]}`),
			Goal:  json.RawMessage(`{"op":"lt","args":[{"var":"x"},{"lit":101}]}`),
			Step:  json.RawMessage(`{"op":"add","args":[{"var":"x"},{"lit":1}]}`),
		}

		new := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"and","args":[{"op":"ge","args":[{"var":"x"},{"lit":0}]},{"op":"le","args":[{"var":"x"},{"lit":1000}]}]}`),
			Goal:  json.RawMessage(`{"op":"implies","args":[{"var":"p"},{"var":"q"}]}`),
			Step:  json.RawMessage(`{"op":"mul","args":[{"var":"x"},{"lit":2}]}`),
		}

		diff := ComputeSpecDiff(old, new)

		if !diff.InvChanged || !diff.GoalChanged || !diff.StepChanged {
			t.Error("all fields should be marked as changed")
		}
		// With these changes, should be major or structural
		if diff.Magnitude == DiffTrivial || diff.Magnitude == DiffMinor {
			t.Errorf("expected DiffMajor or DiffStructural for significant changes, got %s", diff.Magnitude)
		}
	})

	t.Run("nil specs", func(t *testing.T) {
		diff := ComputeSpecDiff(nil, nil)
		if diff.Magnitude != DiffStructural {
			t.Errorf("expected DiffStructural for nil specs, got %s", diff.Magnitude)
		}

		spec := &knowledge.SpecContent{State: "Nat"}
		diff = ComputeSpecDiff(nil, spec)
		if diff.Magnitude != DiffStructural {
			t.Errorf("expected DiffStructural for nil old spec, got %s", diff.Magnitude)
		}

		diff = ComputeSpecDiff(spec, nil)
		if diff.Magnitude != DiffStructural {
			t.Errorf("expected DiffStructural for nil new spec, got %s", diff.Magnitude)
		}
	})

	t.Run("field diffs populated", func(t *testing.T) {
		old := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"le"}`),
			Goal:  json.RawMessage(`{"op":"lt"}`),
		}

		new := &knowledge.SpecContent{
			State: "Nat",
			Inv:   json.RawMessage(`{"op":"ge"}`),
			Goal:  json.RawMessage(`{"op":"gt"}`),
		}

		diff := ComputeSpecDiff(old, new)

		if diff.FieldDiffs["inv"] == nil {
			t.Error("expected inv field diff")
		}
		if diff.FieldDiffs["goal"] == nil {
			t.Error("expected goal field diff")
		}
		if diff.FieldDiffs["inv"].FieldName != "inv" {
			t.Error("expected correct field name in diff")
		}
	})
}

func TestComputeFieldDiff(t *testing.T) {
	t.Run("identical fields", func(t *testing.T) {
		val := json.RawMessage(`{"op":"le","args":[{"var":"x"}]}`)
		fd := computeFieldDiff("test", val, val)

		if fd.Similarity != 1.0 {
			t.Errorf("expected similarity 1.0, got %f", fd.Similarity)
		}
		if fd.TokensAdded != 0 || fd.TokensRemoved != 0 {
			t.Error("expected no tokens added or removed")
		}
	})

	t.Run("different fields", func(t *testing.T) {
		old := json.RawMessage(`{"op":"le","args":[{"var":"x"}]}`)
		new := json.RawMessage(`{"op":"ge","args":[{"var":"y"},{"lit":100}]}`)

		fd := computeFieldDiff("test", old, new)

		if fd.Similarity >= 1.0 {
			t.Error("expected similarity < 1.0 for different fields")
		}
		if fd.FieldName != "test" {
			t.Errorf("expected field name 'test', got '%s'", fd.FieldName)
		}
	})

	t.Run("empty fields", func(t *testing.T) {
		fd := computeFieldDiff("test", nil, nil)
		if fd.Similarity != 1.0 {
			t.Errorf("expected similarity 1.0 for empty fields, got %f", fd.Similarity)
		}

		fd = computeFieldDiff("test", nil, json.RawMessage(`{"op":"le"}`))
		if fd.Similarity != 0.0 {
			t.Errorf("expected similarity 0.0 when one field empty, got %f", fd.Similarity)
		}
	})
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "simple words",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "json-like",
			input:    `{"op":"le","args":[1,2]}`,
			expected: []string{"op", "le", "args", "1", "2"},
		},
		{
			name:     "mixed case",
			input:    "HelloWorld ABC123",
			expected: []string{"helloworld", "abc123"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
		{
			name:     "only punctuation",
			input:    ".,!?;:",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenize(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d tokens, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for i, tok := range result {
				if tok != tt.expected[i] {
					t.Errorf("token %d: expected %s, got %s", i, tt.expected[i], tok)
				}
			}
		})
	}
}

func TestJsonSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        json.RawMessage
		b        json.RawMessage
		minSim   float64
		maxSim   float64
	}{
		{
			name:   "identical",
			a:      json.RawMessage(`{"op":"le"}`),
			b:      json.RawMessage(`{"op":"le"}`),
			minSim: 1.0,
			maxSim: 1.0,
		},
		{
			name:   "completely different",
			a:      json.RawMessage(`{"op":"le"}`),
			b:      json.RawMessage(`{"xyz":"abc"}`),
			minSim: 0.0,
			maxSim: 0.3,
		},
		{
			name:   "similar structure",
			a:      json.RawMessage(`{"op":"le","args":[{"var":"x"}]}`),
			b:      json.RawMessage(`{"op":"ge","args":[{"var":"x"}]}`),
			minSim: 0.5,
			maxSim: 1.0,
		},
		{
			name:   "both empty",
			a:      nil,
			b:      nil,
			minSim: 1.0,
			maxSim: 1.0,
		},
		{
			name:   "one empty",
			a:      json.RawMessage(`{"op":"le"}`),
			b:      nil,
			minSim: 0.0,
			maxSim: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sim := jsonSimilarity(tt.a, tt.b)
			if sim < tt.minSim || sim > tt.maxSim {
				t.Errorf("similarity %f not in expected range [%f, %f]", sim, tt.minSim, tt.maxSim)
			}
		})
	}
}

func TestStringSimilarity(t *testing.T) {
	tests := []struct {
		name   string
		a      string
		b      string
		minSim float64
		maxSim float64
	}{
		{
			name:   "identical",
			a:      "Nat",
			b:      "Nat",
			minSim: 1.0,
			maxSim: 1.0,
		},
		{
			name:   "different",
			a:      "Nat",
			b:      "Int",
			minSim: 0.0,
			maxSim: 0.5,
		},
		{
			name:   "empty",
			a:      "",
			b:      "",
			minSim: 1.0,
			maxSim: 1.0, // Both empty strings are equal, returns 1.0
		},
		{
			name:   "one empty",
			a:      "Nat",
			b:      "",
			minSim: 0.0,
			maxSim: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sim := stringSimilarity(tt.a, tt.b)
			if sim < tt.minSim || sim > tt.maxSim {
				t.Errorf("similarity %f not in expected range [%f, %f]", sim, tt.minSim, tt.maxSim)
			}
		})
	}
}

func TestSpecDiff_IsTransferable(t *testing.T) {
	tests := []struct {
		name       string
		magnitude  DiffMagnitude
		expected   bool
	}{
		{"trivial", DiffTrivial, true},
		{"minor", DiffMinor, true},
		{"major", DiffMajor, false},
		{"structural", DiffStructural, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := &SpecDiff{Magnitude: tt.magnitude}
			if diff.IsTransferable() != tt.expected {
				t.Errorf("expected IsTransferable=%v for %s", tt.expected, tt.magnitude)
			}
		})
	}
}

func TestSpecDiff_RequiresAdaptation(t *testing.T) {
	tests := []struct {
		name          string
		magnitude     DiffMagnitude
		changedFields []string
		expected      bool
	}{
		{"trivial no changes", DiffTrivial, nil, false},
		{"trivial with changes", DiffTrivial, []string{"inv"}, false},
		{"minor with changes", DiffMinor, []string{"inv"}, true},
		{"major with changes", DiffMajor, []string{"inv", "goal"}, true},
		{"minor no changes", DiffMinor, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := &SpecDiff{
				Magnitude:     tt.magnitude,
				ChangedFields: tt.changedFields,
			}
			if diff.RequiresAdaptation() != tt.expected {
				t.Errorf("expected RequiresAdaptation=%v", tt.expected)
			}
		})
	}
}

func TestSpecDiff_SuggestedApproach(t *testing.T) {
	tests := []struct {
		magnitude DiffMagnitude
		expected  string
	}{
		{DiffTrivial, "direct_transfer"},
		{DiffMinor, "adapt_tactics"},
		{DiffMajor, "tactics_as_hints"},
		{DiffStructural, "new_proof_required"},
		{DiffMagnitude("unknown"), "unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.magnitude), func(t *testing.T) {
			diff := &SpecDiff{Magnitude: tt.magnitude}
			if approach := diff.SuggestedApproach(); approach != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, approach)
			}
		})
	}
}

func TestComputeMagnitude(t *testing.T) {
	tests := []struct {
		name     string
		diff     *SpecDiff
		expected DiffMagnitude
	}{
		{
			name:     "state changed",
			diff:     &SpecDiff{StateChanged: true},
			expected: DiffStructural,
		},
		{
			name:     "no changes",
			diff:     &SpecDiff{},
			expected: DiffTrivial,
		},
		{
			name: "high similarity single change",
			diff: &SpecDiff{
				InvChanged:    true,
				ChangedFields: []string{"inv"},
				FieldDiffs: map[string]*FieldDiff{
					"inv": {Similarity: 0.95},
				},
			},
			expected: DiffTrivial,
		},
		{
			name: "low similarity multiple changes",
			diff: &SpecDiff{
				InvChanged:    true,
				GoalChanged:   true,
				StepChanged:   true,
				ChangedFields: []string{"inv", "goal", "step"},
				FieldDiffs: map[string]*FieldDiff{
					"inv":  {Similarity: 0.3},
					"goal": {Similarity: 0.3},
					"step": {Similarity: 0.3},
				},
			},
			expected: DiffStructural,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := computeMagnitude(tt.diff)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}
