package ir

import (
	"strings"
	"testing"
)

func TestGenerateSpec(t *testing.T) {
	doc, err := LoadFromFile("../../docs/implementation/interfaces/ir-example.json")
	if err != nil {
		t.Fatalf("failed to load IR: %v", err)
	}

	gen := NewLeanGenerator(doc)
	spec, err := gen.GenerateSpec()
	if err != nil {
		t.Fatalf("failed to generate spec: %v", err)
	}

	// Check expected content
	if !strings.Contains(spec, "import Validation.SpecDSL") {
		t.Error("spec should import SpecDSL")
	}
	if !strings.Contains(spec, "def ArithmeticSpec : Spec where") {
		t.Error("spec should define ArithmeticSpec")
	}
	if !strings.Contains(spec, "State := Nat") {
		t.Error("spec should have State := Nat")
	}
	if !strings.Contains(spec, "inv := fun s =>") {
		t.Error("spec should have inv definition")
	}

	t.Logf("Generated spec:\n%s", spec)
}

func TestGenerateCandidate(t *testing.T) {
	doc, err := LoadFromFile("../../docs/implementation/interfaces/ir-example.json")
	if err != nil {
		t.Fatalf("failed to load IR: %v", err)
	}

	gen := NewLeanGenerator(doc)
	candidate, err := gen.GenerateCandidate()
	if err != nil {
		t.Fatalf("failed to generate candidate: %v", err)
	}

	if !strings.Contains(candidate, "def StepTowardGoal : Candidate Validation.Generated.Arithmetic.ArithmeticSpec") {
		t.Error("candidate should define StepTowardGoal with fully-qualified spec reference")
	}
	if !strings.Contains(candidate, "transform := fun s =>") {
		t.Error("candidate should have transform definition")
	}

	t.Logf("Generated candidate:\n%s", candidate)
}

func TestGenerateProof(t *testing.T) {
	doc, err := LoadFromFile("../../docs/implementation/interfaces/ir-example.json")
	if err != nil {
		t.Fatalf("failed to load IR: %v", err)
	}

	gen := NewLeanGenerator(doc)
	proof, err := gen.GenerateProof()
	if err != nil {
		t.Fatalf("failed to generate proof: %v", err)
	}

	if !strings.Contains(proof, "theorem StepTowardGoal_preserves_inv") {
		t.Error("proof should have preserves_inv theorem")
	}
	if !strings.Contains(proof, "theorem StepTowardGoal_respects_step") {
		t.Error("proof should have respects_step theorem")
	}
	if !strings.Contains(proof, "theorem StepTowardGoal_metric_nonincreasing") {
		t.Error("proof should have metric_nonincreasing theorem")
	}

	t.Logf("Generated proof:\n%s", proof)
}

func TestExprToLean(t *testing.T) {
	doc, err := LoadFromFile("../../docs/implementation/interfaces/ir-example.json")
	if err != nil {
		t.Fatalf("failed to load IR: %v", err)
	}

	gen := NewLeanGenerator(doc)

	// Test the transform expression: { "pred": { "var": "s" } }
	transformLean, err := gen.exprToLean(doc.Candidate.Transform, "s")
	if err != nil {
		t.Fatalf("failed to convert transform: %v", err)
	}

	expected := "(Nat.pred s)"
	if transformLean != expected {
		t.Errorf("expected %q, got %q", expected, transformLean)
	}
}
