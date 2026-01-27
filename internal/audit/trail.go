// Package audit provides audit trail and compliance tracking.
package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// EntryType identifies the type of audit entry.
type EntryType string

const (
	// EntryValidation records a validation attempt.
	EntryValidation EntryType = "validation"
	// EntryCandidate records a candidate generation/modification.
	EntryCandidate EntryType = "candidate"
	// EntryProofAccept records a proof acceptance decision.
	EntryProofAccept EntryType = "proof_accept"
	// EntryProofReject records a proof rejection.
	EntryProofReject EntryType = "proof_reject"
	// EntryConfigChange records a configuration change.
	EntryConfigChange EntryType = "config_change"
	// EntryRewrite records a rewrite operation.
	EntryRewrite EntryType = "rewrite"
	// EntryRepair records a repair attempt.
	EntryRepair EntryType = "repair"
	// EntrySystemStart records system startup.
	EntrySystemStart EntryType = "system_start"
	// EntrySystemStop records system shutdown.
	EntrySystemStop EntryType = "system_stop"
)

// Entry represents a single audit trail entry.
type Entry struct {
	// ID is the unique identifier for this entry.
	ID string `json:"id"`

	// Type identifies the kind of entry.
	Type EntryType `json:"type"`

	// Timestamp when the entry was created.
	Timestamp time.Time `json:"timestamp"`

	// Actor identifies who/what triggered this entry.
	Actor string `json:"actor"`

	// Action describes what happened.
	Action string `json:"action"`

	// Subject is the primary object affected.
	Subject string `json:"subject"`

	// Details contains additional structured information.
	Details map[string]interface{} `json:"details,omitempty"`

	// PreviousHash links to the previous entry (chain of custody).
	PreviousHash string `json:"previous_hash"`

	// Hash is the cryptographic hash of this entry.
	Hash string `json:"hash"`

	// Signature is an optional cryptographic signature.
	Signature string `json:"signature,omitempty"`
}

// Trail manages the audit trail.
type Trail struct {
	mu       sync.RWMutex
	entries  []*Entry
	path     string
	lastHash string
	actor    string
}

// NewTrail creates a new audit trail.
func NewTrail(actor string) *Trail {
	return &Trail{
		entries: make([]*Entry, 0),
		actor:   actor,
	}
}

// NewPersistentTrail creates a trail with file persistence.
func NewPersistentTrail(actor, path string) (*Trail, error) {
	t := &Trail{
		entries: make([]*Entry, 0),
		path:    path,
		actor:   actor,
	}

	// Try to load existing trail
	if err := t.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("loading trail: %w", err)
	}

	// Record system start
	t.RecordSystemStart()

	return t, nil
}

// Record adds a new entry to the trail.
func (t *Trail) Record(entryType EntryType, action, subject string, details map[string]interface{}) *Entry {
	t.mu.Lock()
	defer t.mu.Unlock()

	entry := &Entry{
		ID:           generateEntryID(),
		Type:         entryType,
		Timestamp:    time.Now(),
		Actor:        t.actor,
		Action:       action,
		Subject:      subject,
		Details:      details,
		PreviousHash: t.lastHash,
	}

	// Compute hash
	entry.Hash = ComputeEntryHash(entry)
	t.lastHash = entry.Hash

	t.entries = append(t.entries, entry)

	// Auto-save if persistent
	if t.path != "" {
		_ = t.save()
	}

	return entry
}

// RecordValidation records a validation attempt.
func (t *Trail) RecordValidation(specName, candidateName string, success bool, duration time.Duration, details map[string]interface{}) *Entry {
	if details == nil {
		details = make(map[string]interface{})
	}
	details["spec_name"] = specName
	details["candidate_name"] = candidateName
	details["success"] = success
	details["duration_ms"] = duration.Milliseconds()

	action := "validation_failed"
	if success {
		action = "validation_succeeded"
	}

	return t.Record(EntryValidation, action, specName+"/"+candidateName, details)
}

// RecordProofDecision records a proof accept/reject decision.
func (t *Trail) RecordProofDecision(accept bool, reason string, metrics map[string]interface{}) *Entry {
	entryType := EntryProofReject
	action := "proof_rejected"
	if accept {
		entryType = EntryProofAccept
		action = "proof_accepted"
	}

	details := map[string]interface{}{
		"reason": reason,
	}
	for k, v := range metrics {
		details[k] = v
	}

	return t.Record(entryType, action, "", details)
}

// RecordRewrite records a rewrite operation.
func (t *Trail) RecordRewrite(ruleName string, original, rewritten string) *Entry {
	return t.Record(EntryRewrite, "applied_rule_"+ruleName, ruleName, map[string]interface{}{
		"rule":      ruleName,
		"original":  original,
		"rewritten": rewritten,
	})
}

// RecordRepair records a repair attempt.
func (t *Trail) RecordRepair(repairName string, success bool, details map[string]interface{}) *Entry {
	action := "repair_attempted"
	if success {
		action = "repair_succeeded"
	}
	if details == nil {
		details = make(map[string]interface{})
	}
	details["repair_name"] = repairName
	details["success"] = success

	return t.Record(EntryRepair, action, repairName, details)
}

// RecordConfigChange records a configuration change.
func (t *Trail) RecordConfigChange(configKey string, oldValue, newValue interface{}) *Entry {
	return t.Record(EntryConfigChange, "config_changed", configKey, map[string]interface{}{
		"key":       configKey,
		"old_value": oldValue,
		"new_value": newValue,
	})
}

// RecordSystemStart records system startup.
func (t *Trail) RecordSystemStart() *Entry {
	return t.Record(EntrySystemStart, "system_started", "system", map[string]interface{}{
		"version": "1.0.0", // Could be injected
	})
}

// RecordSystemStop records system shutdown.
func (t *Trail) RecordSystemStop() *Entry {
	return t.Record(EntrySystemStop, "system_stopped", "system", nil)
}

// GetEntries returns all entries.
func (t *Trail) GetEntries() []*Entry {
	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make([]*Entry, len(t.entries))
	copy(result, t.entries)
	return result
}

// GetEntriesByType returns entries of a specific type.
func (t *Trail) GetEntriesByType(entryType EntryType) []*Entry {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var result []*Entry
	for _, e := range t.entries {
		if e.Type == entryType {
			result = append(result, e)
		}
	}
	return result
}

// GetEntriesSince returns entries since a given timestamp.
func (t *Trail) GetEntriesSince(since time.Time) []*Entry {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var result []*Entry
	for _, e := range t.entries {
		if e.Timestamp.After(since) || e.Timestamp.Equal(since) {
			result = append(result, e)
		}
	}
	return result
}

// Verify verifies the integrity of the audit trail.
func (t *Trail) Verify() (bool, []string) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var errors []string
	previousHash := ""

	for i, entry := range t.entries {
		// Check chain linkage
		if entry.PreviousHash != previousHash {
			errors = append(errors, fmt.Sprintf("entry %d: chain broken (expected %s, got %s)",
				i, previousHash, entry.PreviousHash))
		}

		// Verify hash
		expectedHash := ComputeEntryHash(entry)
		if entry.Hash != expectedHash {
			errors = append(errors, fmt.Sprintf("entry %d: hash mismatch (expected %s, got %s)",
				i, expectedHash, entry.Hash))
		}

		previousHash = entry.Hash
	}

	return len(errors) == 0, errors
}

// save persists the trail to disk.
func (t *Trail) save() error {
	if t.path == "" {
		return nil
	}

	data, err := json.MarshalIndent(t.entries, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(t.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmpPath := t.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, t.path)
}

// Load restores the trail from disk.
func (t *Trail) Load() error {
	if t.path == "" {
		return nil
	}

	data, err := os.ReadFile(t.path)
	if err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if err := json.Unmarshal(data, &t.entries); err != nil {
		return err
	}

	// Restore last hash
	if len(t.entries) > 0 {
		t.lastHash = t.entries[len(t.entries)-1].Hash
	}

	return nil
}

// Export exports the trail to a file in the specified format.
func (t *Trail) Export(path string, format string) error {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var data []byte
	var err error

	switch format {
	case "json":
		data, err = json.MarshalIndent(t.entries, "", "  ")
	case "jsonl":
		// JSON Lines format
		for _, entry := range t.entries {
			line, e := json.Marshal(entry)
			if e != nil {
				return e
			}
			data = append(data, line...)
			data = append(data, '\n')
		}
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// generateEntryID creates a unique entry ID.
func generateEntryID() string {
	return time.Now().Format("20060102150405.000000000")
}

// Summary provides a summary of the audit trail.
type Summary struct {
	TotalEntries    int                  `json:"total_entries"`
	ByType          map[EntryType]int    `json:"by_type"`
	TimeRange       TimeRange            `json:"time_range"`
	ValidationStats ValidationStats      `json:"validation_stats"`
	IntegrityValid  bool                 `json:"integrity_valid"`
}

// TimeRange represents a time range.
type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// ValidationStats contains statistics about validations.
type ValidationStats struct {
	Total     int     `json:"total"`
	Succeeded int     `json:"succeeded"`
	Failed    int     `json:"failed"`
	Rate      float64 `json:"success_rate"`
}

// Summarize creates a summary of the audit trail.
func (t *Trail) Summarize() *Summary {
	t.mu.RLock()
	defer t.mu.RUnlock()

	summary := &Summary{
		TotalEntries: len(t.entries),
		ByType:       make(map[EntryType]int),
	}

	if len(t.entries) == 0 {
		return summary
	}

	summary.TimeRange.Start = t.entries[0].Timestamp
	summary.TimeRange.End = t.entries[len(t.entries)-1].Timestamp

	for _, entry := range t.entries {
		summary.ByType[entry.Type]++

		if entry.Type == EntryValidation {
			summary.ValidationStats.Total++
			if success, ok := entry.Details["success"].(bool); ok && success {
				summary.ValidationStats.Succeeded++
			} else {
				summary.ValidationStats.Failed++
			}
		}
	}

	if summary.ValidationStats.Total > 0 {
		summary.ValidationStats.Rate = float64(summary.ValidationStats.Succeeded) / float64(summary.ValidationStats.Total)
	}

	valid, _ := t.Verify()
	summary.IntegrityValid = valid

	return summary
}
