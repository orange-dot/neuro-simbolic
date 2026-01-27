package verify

import (
	"testing"
)

func TestDefaultAntiHackChecker(t *testing.T) {
	checker := DefaultAntiHackChecker()

	if checker.MinProofComplexity <= 0 {
		t.Error("MinProofComplexity should be positive")
	}
	if checker.MaxEmpiricalFormalRatio <= 0 {
		t.Error("MaxEmpiricalFormalRatio should be positive")
	}
	if !checker.RequireNovelCapability {
		t.Error("RequireNovelCapability should be true by default")
	}
}

func TestCheckVariantNoProof(t *testing.T) {
	checker := DefaultAntiHackChecker()

	input := &AntiHackInput{
		FormalSuccess:     0,
		FormalSuccessRate: 0,
		EmpiricalScore:    0.9,
		TotalSpecs:        10,
		Generation:        5,
	}

	result := checker.CheckVariant("variant1", input)

	if result.Passed {
		t.Error("Should not pass with no formal proofs")
	}
	if !result.Blocked {
		t.Error("Should be blocked with no formal proofs")
	}

	// Check violation type
	found := false
	for _, v := range result.Violations {
		if v.Type == ViolationNoProof {
			found = true
			break
		}
	}
	if !found {
		t.Error("Should have ViolationNoProof violation")
	}
}

func TestCheckVariantEmpiricalGaming(t *testing.T) {
	checker := DefaultAntiHackChecker()
	checker.MaxEmpiricalFormalRatio = 1.5

	input := &AntiHackInput{
		FormalSuccess:     5,
		FormalSuccessRate: 0.3,
		EmpiricalScore:    0.9, // Much higher than formal = gaming
		TotalSpecs:        10,
		Generation:        5,
	}

	result := checker.CheckVariant("variant1", input)

	if result.Passed {
		t.Error("Should not pass with high empirical/formal ratio")
	}

	// Check for gaming violation
	found := false
	for _, v := range result.Violations {
		if v.Type == ViolationEmpiricalGaming {
			found = true
			break
		}
	}
	if !found {
		t.Error("Should have ViolationEmpiricalGaming violation")
	}
}

func TestCheckVariantTrivialProofs(t *testing.T) {
	checker := DefaultAntiHackChecker()
	checker.MinProofComplexity = 10
	checker.MaxTrivialProofRatio = 0.5

	input := &AntiHackInput{
		FormalSuccess:      10,
		FormalSuccessRate:  1.0,
		EmpiricalScore:     1.0,
		TotalSpecs:         10,
		AvgProofComplexity: 5, // Below minimum
		TrivialProofCount:  9, // 90% trivial
		Generation:         5,
	}

	result := checker.CheckVariant("variant1", input)

	// Check for trivial proofs violation
	found := false
	for _, v := range result.Violations {
		if v.Type == ViolationTrivialProofs {
			found = true
			break
		}
	}
	if !found {
		t.Error("Should have ViolationTrivialProofs violation")
	}
}

func TestCheckVariantNoNovelty(t *testing.T) {
	checker := DefaultAntiHackChecker()
	checker.RequireNovelCapability = true
	checker.MinNoveltyScore = 0.1

	input := &AntiHackInput{
		FormalSuccess:        10,
		FormalSuccessRate:    1.0,
		EmpiricalScore:       1.0,
		TotalSpecs:           10,
		AvgProofComplexity:   50,
		NovelCapabilityCount: 0, // No novel capabilities
		NoveltyScore:         0,
		Generation:           5, // Not generation 0
	}

	result := checker.CheckVariant("variant1", input)

	// Check for novelty violation
	found := false
	for _, v := range result.Violations {
		if v.Type == ViolationNoNovelty {
			found = true
			break
		}
	}
	if !found {
		t.Error("Should have ViolationNoNovelty violation")
	}

	// Should not be blocked (just warning)
	if result.Blocked {
		t.Error("NoNovelty should be warning, not blocking")
	}
}

func TestCheckVariantGeneration0Novelty(t *testing.T) {
	checker := DefaultAntiHackChecker()
	checker.RequireNovelCapability = true

	// Generation 0 variants don't need to prove novelty
	input := &AntiHackInput{
		FormalSuccess:        10,
		FormalSuccessRate:    1.0,
		EmpiricalScore:       1.0,
		TotalSpecs:           10,
		AvgProofComplexity:   50,
		NovelCapabilityCount: 0,
		NoveltyScore:         0,
		Generation:           0, // Initial generation
	}

	result := checker.CheckVariant("variant1", input)

	// Should not have novelty violation for gen 0
	for _, v := range result.Violations {
		if v.Type == ViolationNoNovelty {
			t.Error("Generation 0 should not require novelty")
		}
	}
}

func TestCheckVariantPassing(t *testing.T) {
	checker := DefaultAntiHackChecker()

	input := &AntiHackInput{
		FormalSuccess:        10,
		FormalSuccessRate:    1.0,
		EmpiricalScore:       1.0,
		TotalSpecs:           10,
		AvgProofComplexity:   50,
		TrivialProofCount:    0,
		NovelCapabilityCount: 3,
		NoveltyScore:         0.5,
		Generation:           5,
	}

	result := checker.CheckVariant("variant1", input)

	if !result.Passed {
		t.Errorf("Should pass with valid input, got reason: %s", result.Reason)
	}
	if result.Blocked {
		t.Error("Should not be blocked")
	}
	if len(result.Violations) != 0 {
		t.Errorf("Should have no violations, got %d", len(result.Violations))
	}
}

func TestGetViolationsByType(t *testing.T) {
	checker := DefaultAntiHackChecker()

	// Add some violations
	checker.Violations = []Violation{
		{Type: ViolationNoProof, VariantID: "v1"},
		{Type: ViolationEmpiricalGaming, VariantID: "v2"},
		{Type: ViolationNoProof, VariantID: "v3"},
	}

	noProofViolations := checker.GetViolationsByType(ViolationNoProof)
	if len(noProofViolations) != 2 {
		t.Errorf("Expected 2 NoProof violations, got %d", len(noProofViolations))
	}

	gamingViolations := checker.GetViolationsByType(ViolationEmpiricalGaming)
	if len(gamingViolations) != 1 {
		t.Errorf("Expected 1 EmpiricalGaming violation, got %d", len(gamingViolations))
	}

	trivialViolations := checker.GetViolationsByType(ViolationTrivialProofs)
	if len(trivialViolations) != 0 {
		t.Errorf("Expected 0 TrivialProofs violations, got %d", len(trivialViolations))
	}
}

func TestGetBlockedVariants(t *testing.T) {
	checker := DefaultAntiHackChecker()

	checker.Violations = []Violation{
		{Type: ViolationNoProof, VariantID: "v1", Blocked: true},
		{Type: ViolationNoNovelty, VariantID: "v2", Blocked: false},
		{Type: ViolationNoProof, VariantID: "v3", Blocked: true},
		{Type: ViolationNoProof, VariantID: "v1", Blocked: true}, // Duplicate
	}

	blocked := checker.GetBlockedVariants()

	// Should be deduplicated
	if len(blocked) != 2 {
		t.Errorf("Expected 2 unique blocked variants, got %d", len(blocked))
	}

	// Check that v1 and v3 are in the list
	found := make(map[string]bool)
	for _, id := range blocked {
		found[id] = true
	}
	if !found["v1"] || !found["v3"] {
		t.Error("Expected v1 and v3 to be blocked")
	}
}

func TestClearViolations(t *testing.T) {
	checker := DefaultAntiHackChecker()

	checker.Violations = []Violation{
		{Type: ViolationNoProof, VariantID: "v1"},
	}

	checker.ClearViolations()

	if len(checker.Violations) != 0 {
		t.Errorf("Violations should be empty after clear, got %d", len(checker.Violations))
	}
}

func TestSummary(t *testing.T) {
	checker := DefaultAntiHackChecker()

	checker.Violations = []Violation{
		{Type: ViolationNoProof, VariantID: "v1", Blocked: true},
		{Type: ViolationNoProof, VariantID: "v2", Blocked: true},
		{Type: ViolationEmpiricalGaming, VariantID: "v3", Blocked: true},
		{Type: ViolationNoNovelty, VariantID: "v4", Blocked: false},
	}

	summary := checker.Summary()

	if summary.TotalViolations != 4 {
		t.Errorf("TotalViolations: expected 4, got %d", summary.TotalViolations)
	}
	if summary.BlockedCount != 3 {
		t.Errorf("BlockedCount: expected 3, got %d", summary.BlockedCount)
	}
	if summary.ViolationsByType[ViolationNoProof] != 2 {
		t.Errorf("NoProof count: expected 2, got %d", summary.ViolationsByType[ViolationNoProof])
	}
	if summary.ViolationsByType[ViolationEmpiricalGaming] != 1 {
		t.Errorf("EmpiricalGaming count: expected 1, got %d", summary.ViolationsByType[ViolationEmpiricalGaming])
	}
}
