package audit

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewTrail(t *testing.T) {
	trail := NewTrail("test-actor")
	if trail == nil {
		t.Fatal("expected trail to be non-nil")
	}
	if trail.actor != "test-actor" {
		t.Errorf("expected actor 'test-actor', got '%s'", trail.actor)
	}
	if len(trail.entries) != 0 {
		t.Errorf("expected empty entries, got %d", len(trail.entries))
	}
}

func TestNewPersistentTrail(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "audit_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	trailPath := filepath.Join(tmpDir, "trail.json")

	trail, err := NewPersistentTrail("test-actor", trailPath)
	if err != nil {
		t.Fatalf("failed to create persistent trail: %v", err)
	}
	if trail == nil {
		t.Fatal("expected trail to be non-nil")
	}
	if trail.path != trailPath {
		t.Errorf("expected path '%s', got '%s'", trailPath, trail.path)
	}

	// Should have system start entry
	entries := trail.GetEntries()
	if len(entries) < 1 {
		t.Error("expected at least one entry (system_start)")
	}
	if entries[0].Type != EntrySystemStart {
		t.Errorf("expected first entry to be system_start, got %s", entries[0].Type)
	}
}

func TestNewPersistentTrail_LoadExisting(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "audit_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	trailPath := filepath.Join(tmpDir, "trail.json")

	// Create first trail and add entries
	trail1, err := NewPersistentTrail("actor1", trailPath)
	if err != nil {
		t.Fatalf("failed to create first trail: %v", err)
	}
	trail1.Record(EntryCandidate, "test_action", "test_subject", nil)

	// Create second trail - should load existing
	trail2, err := NewPersistentTrail("actor2", trailPath)
	if err != nil {
		t.Fatalf("failed to create second trail: %v", err)
	}

	entries := trail2.GetEntries()
	// Should have: system_start from trail1 + candidate + system_start from trail2
	if len(entries) < 3 {
		t.Errorf("expected at least 3 entries, got %d", len(entries))
	}
}

func TestTrail_Record(t *testing.T) {
	trail := NewTrail("test-actor")

	entry := trail.Record(EntryCandidate, "generate_candidate", "spec1", map[string]interface{}{
		"iterations": 5,
	})

	if entry == nil {
		t.Fatal("expected entry to be non-nil")
	}
	if entry.Type != EntryCandidate {
		t.Errorf("expected type EntryCandidate, got %s", entry.Type)
	}
	if entry.Action != "generate_candidate" {
		t.Errorf("expected action 'generate_candidate', got '%s'", entry.Action)
	}
	if entry.Subject != "spec1" {
		t.Errorf("expected subject 'spec1', got '%s'", entry.Subject)
	}
	if entry.Actor != "test-actor" {
		t.Errorf("expected actor 'test-actor', got '%s'", entry.Actor)
	}
	if entry.Details["iterations"] != 5 {
		t.Errorf("expected iterations 5, got %v", entry.Details["iterations"])
	}
	if entry.Hash == "" {
		t.Error("expected hash to be computed")
	}
	if entry.ID == "" {
		t.Error("expected ID to be generated")
	}
}

func TestTrail_RecordValidation(t *testing.T) {
	tests := []struct {
		name          string
		specName      string
		candidateName string
		success       bool
		duration      time.Duration
		wantAction    string
	}{
		{
			name:          "successful validation",
			specName:      "spec1",
			candidateName: "candidate1",
			success:       true,
			duration:      100 * time.Millisecond,
			wantAction:    "validation_succeeded",
		},
		{
			name:          "failed validation",
			specName:      "spec2",
			candidateName: "candidate2",
			success:       false,
			duration:      50 * time.Millisecond,
			wantAction:    "validation_failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trail := NewTrail("test-actor")
			entry := trail.RecordValidation(tt.specName, tt.candidateName, tt.success, tt.duration, nil)

			if entry.Type != EntryValidation {
				t.Errorf("expected type EntryValidation, got %s", entry.Type)
			}
			if entry.Action != tt.wantAction {
				t.Errorf("expected action '%s', got '%s'", tt.wantAction, entry.Action)
			}
			if entry.Subject != tt.specName+"/"+tt.candidateName {
				t.Errorf("expected subject '%s', got '%s'", tt.specName+"/"+tt.candidateName, entry.Subject)
			}
			if entry.Details["success"] != tt.success {
				t.Errorf("expected success %v, got %v", tt.success, entry.Details["success"])
			}
			if entry.Details["duration_ms"] != tt.duration.Milliseconds() {
				t.Errorf("expected duration_ms %d, got %v", tt.duration.Milliseconds(), entry.Details["duration_ms"])
			}
		})
	}
}

func TestTrail_RecordProofDecision(t *testing.T) {
	tests := []struct {
		name       string
		accept     bool
		wantType   EntryType
		wantAction string
	}{
		{
			name:       "accept proof",
			accept:     true,
			wantType:   EntryProofAccept,
			wantAction: "proof_accepted",
		},
		{
			name:       "reject proof",
			accept:     false,
			wantType:   EntryProofReject,
			wantAction: "proof_rejected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trail := NewTrail("test-actor")
			entry := trail.RecordProofDecision(tt.accept, "test reason", map[string]interface{}{
				"confidence": 0.95,
			})

			if entry.Type != tt.wantType {
				t.Errorf("expected type %s, got %s", tt.wantType, entry.Type)
			}
			if entry.Action != tt.wantAction {
				t.Errorf("expected action '%s', got '%s'", tt.wantAction, entry.Action)
			}
			if entry.Details["reason"] != "test reason" {
				t.Errorf("expected reason 'test reason', got '%v'", entry.Details["reason"])
			}
			if entry.Details["confidence"] != 0.95 {
				t.Errorf("expected confidence 0.95, got %v", entry.Details["confidence"])
			}
		})
	}
}

func TestTrail_RecordRewrite(t *testing.T) {
	trail := NewTrail("test-actor")
	entry := trail.RecordRewrite("simplify", "x + 0", "x")

	if entry.Type != EntryRewrite {
		t.Errorf("expected type EntryRewrite, got %s", entry.Type)
	}
	if entry.Action != "applied_rule_simplify" {
		t.Errorf("expected action 'applied_rule_simplify', got '%s'", entry.Action)
	}
	if entry.Details["original"] != "x + 0" {
		t.Errorf("expected original 'x + 0', got '%v'", entry.Details["original"])
	}
	if entry.Details["rewritten"] != "x" {
		t.Errorf("expected rewritten 'x', got '%v'", entry.Details["rewritten"])
	}
}

func TestTrail_RecordRepair(t *testing.T) {
	tests := []struct {
		name       string
		repairName string
		success    bool
		wantAction string
	}{
		{
			name:       "successful repair",
			repairName: "fix_invariant",
			success:    true,
			wantAction: "repair_succeeded",
		},
		{
			name:       "attempted repair",
			repairName: "fix_goal",
			success:    false,
			wantAction: "repair_attempted",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trail := NewTrail("test-actor")
			entry := trail.RecordRepair(tt.repairName, tt.success, nil)

			if entry.Type != EntryRepair {
				t.Errorf("expected type EntryRepair, got %s", entry.Type)
			}
			if entry.Action != tt.wantAction {
				t.Errorf("expected action '%s', got '%s'", tt.wantAction, entry.Action)
			}
			if entry.Details["repair_name"] != tt.repairName {
				t.Errorf("expected repair_name '%s', got '%v'", tt.repairName, entry.Details["repair_name"])
			}
			if entry.Details["success"] != tt.success {
				t.Errorf("expected success %v, got %v", tt.success, entry.Details["success"])
			}
		})
	}
}

func TestTrail_RecordConfigChange(t *testing.T) {
	trail := NewTrail("test-actor")
	entry := trail.RecordConfigChange("max_iterations", 10, 20)

	if entry.Type != EntryConfigChange {
		t.Errorf("expected type EntryConfigChange, got %s", entry.Type)
	}
	if entry.Action != "config_changed" {
		t.Errorf("expected action 'config_changed', got '%s'", entry.Action)
	}
	if entry.Subject != "max_iterations" {
		t.Errorf("expected subject 'max_iterations', got '%s'", entry.Subject)
	}
	if entry.Details["old_value"] != 10 {
		t.Errorf("expected old_value 10, got %v", entry.Details["old_value"])
	}
	if entry.Details["new_value"] != 20 {
		t.Errorf("expected new_value 20, got %v", entry.Details["new_value"])
	}
}

func TestTrail_GetEntries(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)
	trail.Record(EntryRewrite, "action3", "subject3", nil)

	entries := trail.GetEntries()
	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}

	// Verify it's a copy (modifying returned slice shouldn't affect original)
	entries[0] = nil
	originalEntries := trail.GetEntries()
	if originalEntries[0] == nil {
		t.Error("GetEntries should return a copy")
	}
}

func TestTrail_GetEntriesByType(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)
	trail.Record(EntryCandidate, "action3", "subject3", nil)
	trail.Record(EntryRewrite, "action4", "subject4", nil)

	candidateEntries := trail.GetEntriesByType(EntryCandidate)
	if len(candidateEntries) != 2 {
		t.Errorf("expected 2 candidate entries, got %d", len(candidateEntries))
	}

	validationEntries := trail.GetEntriesByType(EntryValidation)
	if len(validationEntries) != 1 {
		t.Errorf("expected 1 validation entry, got %d", len(validationEntries))
	}

	systemEntries := trail.GetEntriesByType(EntrySystemStart)
	if len(systemEntries) != 0 {
		t.Errorf("expected 0 system_start entries, got %d", len(systemEntries))
	}
}

func TestTrail_GetEntriesSince(t *testing.T) {
	trail := NewTrail("test-actor")

	// Record some entries with small delays to ensure different timestamps
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	time.Sleep(10 * time.Millisecond)
	midpoint := time.Now()
	time.Sleep(10 * time.Millisecond)
	trail.Record(EntryValidation, "action2", "subject2", nil)
	trail.Record(EntryRewrite, "action3", "subject3", nil)

	entriesSince := trail.GetEntriesSince(midpoint)
	if len(entriesSince) != 2 {
		t.Errorf("expected 2 entries since midpoint, got %d", len(entriesSince))
	}
}

func TestTrail_Verify_ValidChain(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)
	trail.Record(EntryRewrite, "action3", "subject3", nil)

	valid, errors := trail.Verify()
	if !valid {
		t.Errorf("expected valid chain, got errors: %v", errors)
	}
	if len(errors) != 0 {
		t.Errorf("expected no errors, got %d", len(errors))
	}
}

func TestTrail_Verify_BrokenChain(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)

	// Manually tamper with an entry
	entries := trail.GetEntries()
	if len(entries) >= 2 {
		trail.mu.Lock()
		trail.entries[1].PreviousHash = "tampered_hash"
		trail.mu.Unlock()
	}

	valid, errors := trail.Verify()
	if valid {
		t.Error("expected invalid chain after tampering")
	}
	if len(errors) == 0 {
		t.Error("expected errors to be reported")
	}
}

func TestTrail_Verify_TamperedHash(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)

	// Tamper with the entry content
	trail.mu.Lock()
	trail.entries[0].Action = "tampered_action"
	trail.mu.Unlock()

	valid, errors := trail.Verify()
	if valid {
		t.Error("expected invalid chain after hash tampering")
	}
	if len(errors) == 0 {
		t.Error("expected hash mismatch error")
	}
}

func TestTrail_SaveLoad(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "audit_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	trailPath := filepath.Join(tmpDir, "trail.json")

	// Create trail and add entries
	trail := NewTrail("test-actor")
	trail.path = trailPath
	trail.Record(EntryCandidate, "action1", "subject1", map[string]interface{}{"key": "value1"})
	trail.Record(EntryValidation, "action2", "subject2", map[string]interface{}{"key": "value2"})

	// Save
	err = trail.save()
	if err != nil {
		t.Fatalf("failed to save trail: %v", err)
	}

	// Create new trail and load
	trail2 := NewTrail("test-actor")
	trail2.path = trailPath
	err = trail2.Load()
	if err != nil {
		t.Fatalf("failed to load trail: %v", err)
	}

	entries := trail2.GetEntries()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries after load, got %d", len(entries))
	}

	// Verify data integrity
	if entries[0].Action != "action1" {
		t.Errorf("expected action 'action1', got '%s'", entries[0].Action)
	}
	if entries[1].Action != "action2" {
		t.Errorf("expected action 'action2', got '%s'", entries[1].Action)
	}

	// Verify lastHash was restored
	if trail2.lastHash != entries[1].Hash {
		t.Error("lastHash should be restored from loaded entries")
	}
}

func TestTrail_Load_EmptyPath(t *testing.T) {
	trail := NewTrail("test-actor")
	err := trail.Load()
	if err != nil {
		t.Errorf("Load with empty path should return nil, got %v", err)
	}
}

func TestTrail_Load_NonExistentFile(t *testing.T) {
	trail := NewTrail("test-actor")
	trail.path = "/nonexistent/path/trail.json"
	err := trail.Load()
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestTrail_Export_JSON(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "audit_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)

	exportPath := filepath.Join(tmpDir, "export.json")
	err = trail.Export(exportPath, "json")
	if err != nil {
		t.Fatalf("failed to export as JSON: %v", err)
	}

	// Verify file exists and has content
	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("failed to read export file: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty export file")
	}
}

func TestTrail_Export_JSONL(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "audit_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	trail := NewTrail("test-actor")
	trail.Record(EntryCandidate, "action1", "subject1", nil)
	trail.Record(EntryValidation, "action2", "subject2", nil)

	exportPath := filepath.Join(tmpDir, "export.jsonl")
	err = trail.Export(exportPath, "jsonl")
	if err != nil {
		t.Fatalf("failed to export as JSONL: %v", err)
	}

	// Verify file exists
	_, err = os.Stat(exportPath)
	if err != nil {
		t.Fatalf("export file should exist: %v", err)
	}
}

func TestTrail_Export_UnsupportedFormat(t *testing.T) {
	trail := NewTrail("test-actor")
	err := trail.Export("/tmp/export.xml", "xml")
	if err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestTrail_Summarize(t *testing.T) {
	trail := NewTrail("test-actor")

	// Empty trail summary
	summary := trail.Summarize()
	if summary.TotalEntries != 0 {
		t.Errorf("expected 0 entries for empty trail, got %d", summary.TotalEntries)
	}

	// Add various entries
	trail.RecordValidation("spec1", "cand1", true, 100*time.Millisecond, nil)
	trail.RecordValidation("spec2", "cand2", false, 50*time.Millisecond, nil)
	trail.RecordValidation("spec3", "cand3", true, 75*time.Millisecond, nil)
	trail.Record(EntryCandidate, "generate", "spec4", nil)

	summary = trail.Summarize()

	if summary.TotalEntries != 4 {
		t.Errorf("expected 4 entries, got %d", summary.TotalEntries)
	}
	if summary.ByType[EntryValidation] != 3 {
		t.Errorf("expected 3 validation entries, got %d", summary.ByType[EntryValidation])
	}
	if summary.ByType[EntryCandidate] != 1 {
		t.Errorf("expected 1 candidate entry, got %d", summary.ByType[EntryCandidate])
	}
	if summary.ValidationStats.Total != 3 {
		t.Errorf("expected 3 total validations, got %d", summary.ValidationStats.Total)
	}
	if summary.ValidationStats.Succeeded != 2 {
		t.Errorf("expected 2 succeeded validations, got %d", summary.ValidationStats.Succeeded)
	}
	if summary.ValidationStats.Failed != 1 {
		t.Errorf("expected 1 failed validation, got %d", summary.ValidationStats.Failed)
	}
	expectedRate := 2.0 / 3.0
	if summary.ValidationStats.Rate != expectedRate {
		t.Errorf("expected success rate %f, got %f", expectedRate, summary.ValidationStats.Rate)
	}
	if !summary.IntegrityValid {
		t.Error("expected integrity to be valid")
	}
}

func TestTrail_ChainIntegrity(t *testing.T) {
	trail := NewTrail("test-actor")

	// Record multiple entries
	e1 := trail.Record(EntryCandidate, "action1", "subject1", nil)
	e2 := trail.Record(EntryValidation, "action2", "subject2", nil)
	e3 := trail.Record(EntryRewrite, "action3", "subject3", nil)

	// Verify chain linkage
	if e1.PreviousHash != "" {
		t.Error("first entry should have empty previous hash")
	}
	if e2.PreviousHash != e1.Hash {
		t.Error("second entry should link to first")
	}
	if e3.PreviousHash != e2.Hash {
		t.Error("third entry should link to second")
	}
}

func TestTrail_ConcurrentAccess(t *testing.T) {
	trail := NewTrail("test-actor")
	done := make(chan bool, 10)

	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(n int) {
			trail.Record(EntryCandidate, "concurrent_action", "concurrent_subject", map[string]interface{}{
				"iteration": n,
			})
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	entries := trail.GetEntries()
	if len(entries) != 10 {
		t.Errorf("expected 10 entries from concurrent writes, got %d", len(entries))
	}

	// Verify chain integrity after concurrent writes
	valid, errors := trail.Verify()
	if !valid {
		t.Errorf("expected valid chain after concurrent writes, got errors: %v", errors)
	}
}
