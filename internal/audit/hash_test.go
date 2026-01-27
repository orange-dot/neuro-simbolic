package audit

import (
	"testing"
	"time"
)

func TestComputeEntryHash(t *testing.T) {
	entry := &Entry{
		ID:           "test-id-001",
		Type:         EntryValidation,
		Timestamp:    time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		Actor:        "test-actor",
		Action:       "test_action",
		Subject:      "test_subject",
		Details:      map[string]interface{}{"key": "value"},
		PreviousHash: "previous_hash_value",
	}

	hash1 := ComputeEntryHash(entry)
	if hash1 == "" {
		t.Error("expected non-empty hash")
	}
	if len(hash1) != 64 { // SHA256 hex = 64 chars
		t.Errorf("expected hash length 64, got %d", len(hash1))
	}

	// Same entry should produce same hash
	hash2 := ComputeEntryHash(entry)
	if hash1 != hash2 {
		t.Error("same entry should produce same hash")
	}

	// Different entry should produce different hash
	entry2 := &Entry{
		ID:           "test-id-002",
		Type:         EntryValidation,
		Timestamp:    time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		Actor:        "test-actor",
		Action:       "test_action",
		Subject:      "test_subject",
		Details:      map[string]interface{}{"key": "value"},
		PreviousHash: "previous_hash_value",
	}
	hash3 := ComputeEntryHash(entry2)
	if hash1 == hash3 {
		t.Error("different entries should produce different hashes")
	}
}

func TestComputeEntryHash_IgnoresHashAndSignature(t *testing.T) {
	entry := &Entry{
		ID:           "test-id-001",
		Type:         EntryValidation,
		Timestamp:    time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		Actor:        "test-actor",
		Action:       "test_action",
		Subject:      "test_subject",
		Details:      nil,
		PreviousHash: "",
		Hash:         "existing_hash",
		Signature:    "existing_signature",
	}

	hash1 := ComputeEntryHash(entry)

	entry.Hash = "different_hash"
	entry.Signature = "different_signature"

	hash2 := ComputeEntryHash(entry)

	if hash1 != hash2 {
		t.Error("hash computation should ignore Hash and Signature fields")
	}
}

func TestNewMerkleTree_Empty(t *testing.T) {
	mt := NewMerkleTree([]*Entry{})
	if mt.Root != nil {
		t.Error("expected nil root for empty tree")
	}
	if mt.RootHash() != "" {
		t.Error("expected empty root hash for empty tree")
	}
}

func TestNewMerkleTree_SingleEntry(t *testing.T) {
	entry := &Entry{
		ID:        "entry-001",
		Type:      EntryValidation,
		Timestamp: time.Now(),
		Actor:     "test-actor",
		Action:    "test_action",
		Subject:   "test_subject",
	}
	entry.Hash = ComputeEntryHash(entry)

	mt := NewMerkleTree([]*Entry{entry})

	if mt.Root == nil {
		t.Fatal("expected non-nil root")
	}
	if mt.RootHash() == "" {
		t.Error("expected non-empty root hash")
	}
	if mt.RootHash() != entry.Hash {
		t.Error("single entry tree root should equal entry hash")
	}
	if len(mt.Leaves) != 1 {
		t.Errorf("expected 1 leaf, got %d", len(mt.Leaves))
	}
}

func TestNewMerkleTree_MultipleEntries(t *testing.T) {
	entries := make([]*Entry, 4)
	for i := 0; i < 4; i++ {
		entries[i] = &Entry{
			ID:        time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:      EntryValidation,
			Timestamp: time.Now(),
			Actor:     "test-actor",
			Action:    "action",
			Subject:   "subject",
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
	}

	mt := NewMerkleTree(entries)

	if mt.Root == nil {
		t.Fatal("expected non-nil root")
	}
	if mt.RootHash() == "" {
		t.Error("expected non-empty root hash")
	}
	if len(mt.Leaves) != 4 {
		t.Errorf("expected 4 leaves, got %d", len(mt.Leaves))
	}
}

func TestNewMerkleTree_OddNumberOfEntries(t *testing.T) {
	entries := make([]*Entry, 3)
	for i := 0; i < 3; i++ {
		entries[i] = &Entry{
			ID:        time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:      EntryValidation,
			Timestamp: time.Now(),
			Actor:     "test-actor",
			Action:    "action",
			Subject:   "subject",
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
	}

	mt := NewMerkleTree(entries)

	if mt.Root == nil {
		t.Fatal("expected non-nil root for odd number of entries")
	}
	if len(mt.Leaves) != 3 {
		t.Errorf("expected 3 leaves, got %d", len(mt.Leaves))
	}
}

func TestMerkleTree_Verify(t *testing.T) {
	entries := make([]*Entry, 4)
	for i := 0; i < 4; i++ {
		entries[i] = &Entry{
			ID:        time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:      EntryValidation,
			Timestamp: time.Now(),
			Actor:     "test-actor",
			Action:    "action",
			Subject:   "subject",
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
	}

	mt := NewMerkleTree(entries)

	// Verify existing entry
	if !mt.Verify(entries[0].Hash) {
		t.Error("expected to verify existing entry")
	}
	if !mt.Verify(entries[2].Hash) {
		t.Error("expected to verify existing entry")
	}

	// Verify non-existing entry
	if mt.Verify("nonexistent_hash") {
		t.Error("expected to not verify non-existing entry")
	}
}

func TestMerkleTree_GetProof(t *testing.T) {
	entries := make([]*Entry, 4)
	for i := 0; i < 4; i++ {
		entries[i] = &Entry{
			ID:        time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:      EntryValidation,
			Timestamp: time.Now(),
			Actor:     "test-actor",
			Action:    "action",
			Subject:   "subject",
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
	}

	mt := NewMerkleTree(entries)

	// Get proof for existing entry
	proof := mt.GetProof(entries[0].Hash)
	if proof == nil {
		t.Error("expected non-nil proof for existing entry")
	}

	// Get proof for non-existing entry
	proof = mt.GetProof("nonexistent_hash")
	if proof != nil {
		t.Error("expected nil proof for non-existing entry")
	}
}

func TestMerkleTree_GetProof_SingleEntry(t *testing.T) {
	entry := &Entry{
		ID:        "entry-001",
		Type:      EntryValidation,
		Timestamp: time.Now(),
		Actor:     "test-actor",
		Action:    "test_action",
		Subject:   "test_subject",
	}
	entry.Hash = ComputeEntryHash(entry)

	mt := NewMerkleTree([]*Entry{entry})

	proof := mt.GetProof(entry.Hash)
	if proof != nil && len(proof) != 0 {
		t.Error("single entry tree should have empty proof")
	}
}

func TestVerifyProof(t *testing.T) {
	entries := make([]*Entry, 4)
	for i := 0; i < 4; i++ {
		entries[i] = &Entry{
			ID:        time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:      EntryValidation,
			Timestamp: time.Now(),
			Actor:     "test-actor",
			Action:    "action",
			Subject:   "subject",
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
	}

	mt := NewMerkleTree(entries)
	rootHash := mt.RootHash()

	// Verify proof for each entry
	for i, entry := range entries {
		proof := mt.GetProof(entry.Hash)
		if !VerifyProof(entry.Hash, rootHash, proof) {
			t.Errorf("expected proof verification to succeed for entry %d", i)
		}
	}

	// Verify with wrong root hash
	proof := mt.GetProof(entries[0].Hash)
	if VerifyProof(entries[0].Hash, "wrong_root_hash", proof) {
		t.Error("expected proof verification to fail with wrong root hash")
	}

	// Verify with wrong entry hash
	if VerifyProof("wrong_entry_hash", rootHash, proof) {
		t.Error("expected proof verification to fail with wrong entry hash")
	}
}

func TestNewChainVerifier(t *testing.T) {
	cv := NewChainVerifier()
	if cv == nil {
		t.Fatal("expected non-nil chain verifier")
	}
}

func TestChainVerifier_VerifyChain_Empty(t *testing.T) {
	cv := NewChainVerifier()
	result := cv.VerifyChain([]*Entry{})

	if !result.Valid {
		t.Error("empty chain should be valid")
	}
	if len(result.Errors) != 0 {
		t.Error("expected no errors for empty chain")
	}
}

func TestChainVerifier_VerifyChain_ValidChain(t *testing.T) {
	cv := NewChainVerifier()

	entries := make([]*Entry, 3)
	previousHash := ""

	for i := 0; i < 3; i++ {
		entries[i] = &Entry{
			ID:           time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:         EntryValidation,
			Timestamp:    time.Now(),
			Actor:        "test-actor",
			Action:       "action",
			Subject:      "subject",
			PreviousHash: previousHash,
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
		previousHash = entries[i].Hash
	}

	result := cv.VerifyChain(entries)

	if !result.Valid {
		t.Errorf("expected valid chain, got errors: %v", result.Errors)
	}
	if result.EntriesVerified != 3 {
		t.Errorf("expected 3 entries verified, got %d", result.EntriesVerified)
	}
}

func TestChainVerifier_VerifyChain_BrokenChain(t *testing.T) {
	cv := NewChainVerifier()

	entries := make([]*Entry, 3)
	previousHash := ""

	for i := 0; i < 3; i++ {
		entries[i] = &Entry{
			ID:           time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:         EntryValidation,
			Timestamp:    time.Now(),
			Actor:        "test-actor",
			Action:       "action",
			Subject:      "subject",
			PreviousHash: previousHash,
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
		previousHash = entries[i].Hash
	}

	// Break the chain
	entries[1].PreviousHash = "broken_hash"

	result := cv.VerifyChain(entries)

	if result.Valid {
		t.Error("expected invalid chain after breaking")
	}
	if len(result.Errors) == 0 {
		t.Error("expected errors to be reported")
	}

	foundChainBreak := false
	for _, err := range result.Errors {
		if err.Type == "chain_break" {
			foundChainBreak = true
			break
		}
	}
	if !foundChainBreak {
		t.Error("expected chain_break error")
	}
}

func TestChainVerifier_VerifyChain_TamperedHash(t *testing.T) {
	cv := NewChainVerifier()

	entries := make([]*Entry, 2)
	previousHash := ""

	for i := 0; i < 2; i++ {
		entries[i] = &Entry{
			ID:           time.Now().Format("20060102150405.000000000") + string(rune('a'+i)),
			Type:         EntryValidation,
			Timestamp:    time.Now(),
			Actor:        "test-actor",
			Action:       "action",
			Subject:      "subject",
			PreviousHash: previousHash,
		}
		entries[i].Hash = ComputeEntryHash(entries[i])
		previousHash = entries[i].Hash
	}

	// Tamper with content
	entries[0].Action = "tampered_action"

	result := cv.VerifyChain(entries)

	if result.Valid {
		t.Error("expected invalid chain after tampering")
	}

	foundHashMismatch := false
	for _, err := range result.Errors {
		if err.Type == "hash_mismatch" {
			foundHashMismatch = true
			break
		}
	}
	if !foundHashMismatch {
		t.Error("expected hash_mismatch error")
	}
}

func TestHashDocument(t *testing.T) {
	doc1 := map[string]interface{}{
		"name":  "test",
		"value": 123,
	}
	doc2 := map[string]interface{}{
		"name":  "test",
		"value": 123,
	}
	doc3 := map[string]interface{}{
		"name":  "different",
		"value": 456,
	}

	hash1, err := HashDocument(doc1)
	if err != nil {
		t.Fatalf("failed to hash document: %v", err)
	}
	if hash1 == "" {
		t.Error("expected non-empty hash")
	}
	if len(hash1) != 64 {
		t.Errorf("expected hash length 64, got %d", len(hash1))
	}

	hash2, err := HashDocument(doc2)
	if err != nil {
		t.Fatalf("failed to hash document: %v", err)
	}
	if hash1 != hash2 {
		t.Error("identical documents should produce same hash")
	}

	hash3, err := HashDocument(doc3)
	if err != nil {
		t.Fatalf("failed to hash document: %v", err)
	}
	if hash1 == hash3 {
		t.Error("different documents should produce different hashes")
	}
}

func TestHashDocument_VariousTypes(t *testing.T) {
	tests := []struct {
		name string
		doc  interface{}
	}{
		{"string", "hello world"},
		{"int", 42},
		{"float", 3.14},
		{"bool", true},
		{"slice", []string{"a", "b", "c"}},
		{"nested map", map[string]interface{}{
			"outer": map[string]interface{}{
				"inner": "value",
			},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashDocument(tt.doc)
			if err != nil {
				t.Fatalf("failed to hash %s: %v", tt.name, err)
			}
			if hash == "" {
				t.Errorf("expected non-empty hash for %s", tt.name)
			}
		})
	}
}
