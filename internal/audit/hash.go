// Package audit provides audit trail and compliance tracking.
package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// ComputeEntryHash computes the SHA256 hash of an audit entry.
// The hash is computed over the entry's content, excluding the Hash and Signature fields.
func ComputeEntryHash(entry *Entry) string {
	// Create a copy without Hash and Signature for hashing
	data := struct {
		ID           string                 `json:"id"`
		Type         EntryType              `json:"type"`
		Timestamp    string                 `json:"timestamp"`
		Actor        string                 `json:"actor"`
		Action       string                 `json:"action"`
		Subject      string                 `json:"subject"`
		Details      map[string]interface{} `json:"details,omitempty"`
		PreviousHash string                 `json:"previous_hash"`
	}{
		ID:           entry.ID,
		Type:         entry.Type,
		Timestamp:    entry.Timestamp.Format("2006-01-02T15:04:05.000000000Z07:00"),
		Actor:        entry.Actor,
		Action:       entry.Action,
		Subject:      entry.Subject,
		Details:      entry.Details,
		PreviousHash: entry.PreviousHash,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return ""
	}

	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// MerkleNode represents a node in a Merkle tree.
type MerkleNode struct {
	Hash  string      `json:"hash"`
	Left  *MerkleNode `json:"left,omitempty"`
	Right *MerkleNode `json:"right,omitempty"`
	Data  string      `json:"data,omitempty"` // Only for leaf nodes
}

// MerkleTree provides Merkle tree construction for integrity verification.
type MerkleTree struct {
	Root   *MerkleNode
	Leaves []*MerkleNode
}

// NewMerkleTree builds a Merkle tree from a list of entries.
func NewMerkleTree(entries []*Entry) *MerkleTree {
	if len(entries) == 0 {
		return &MerkleTree{}
	}

	// Create leaf nodes
	leaves := make([]*MerkleNode, len(entries))
	for i, entry := range entries {
		leaves[i] = &MerkleNode{
			Hash: entry.Hash,
			Data: entry.ID,
		}
	}

	// Build tree from leaves
	root := buildTree(leaves)

	return &MerkleTree{
		Root:   root,
		Leaves: leaves,
	}
}

// buildTree recursively builds a Merkle tree from a list of nodes.
func buildTree(nodes []*MerkleNode) *MerkleNode {
	if len(nodes) == 0 {
		return nil
	}
	if len(nodes) == 1 {
		return nodes[0]
	}

	// Pair nodes and create parents
	var parents []*MerkleNode
	for i := 0; i < len(nodes); i += 2 {
		left := nodes[i]
		var right *MerkleNode
		if i+1 < len(nodes) {
			right = nodes[i+1]
		} else {
			// Duplicate last node if odd number
			right = left
		}

		parent := &MerkleNode{
			Hash:  hashPair(left.Hash, right.Hash),
			Left:  left,
			Right: right,
		}
		parents = append(parents, parent)
	}

	return buildTree(parents)
}

// hashPair computes the hash of two child hashes.
func hashPair(left, right string) string {
	combined := left + right
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

// RootHash returns the root hash of the Merkle tree.
func (mt *MerkleTree) RootHash() string {
	if mt.Root == nil {
		return ""
	}
	return mt.Root.Hash
}

// Verify checks if a given entry is in the tree.
func (mt *MerkleTree) Verify(entryHash string) bool {
	for _, leaf := range mt.Leaves {
		if leaf.Hash == entryHash {
			return true
		}
	}
	return false
}

// GetProof returns the Merkle proof (audit path) for an entry.
func (mt *MerkleTree) GetProof(entryHash string) []ProofNode {
	// Find the leaf
	leafIndex := -1
	for i, leaf := range mt.Leaves {
		if leaf.Hash == entryHash {
			leafIndex = i
			break
		}
	}

	if leafIndex == -1 {
		return nil
	}

	// Build proof path
	return mt.buildProof(leafIndex)
}

// ProofNode represents a node in a Merkle proof.
type ProofNode struct {
	Hash     string `json:"hash"`
	Position string `json:"position"` // "left" or "right"
}

// buildProof constructs the proof path for a leaf at the given index.
func (mt *MerkleTree) buildProof(leafIndex int) []ProofNode {
	if len(mt.Leaves) <= 1 {
		return nil
	}

	var proof []ProofNode
	nodes := make([]*MerkleNode, len(mt.Leaves))
	copy(nodes, mt.Leaves)
	index := leafIndex

	for len(nodes) > 1 {
		var parents []*MerkleNode
		for i := 0; i < len(nodes); i += 2 {
			left := nodes[i]
			var right *MerkleNode
			if i+1 < len(nodes) {
				right = nodes[i+1]
			} else {
				right = left
			}

			// Check if current index is in this pair
			if i == index || i+1 == index {
				if i == index {
					proof = append(proof, ProofNode{
						Hash:     right.Hash,
						Position: "right",
					})
				} else {
					proof = append(proof, ProofNode{
						Hash:     left.Hash,
						Position: "left",
					})
				}
			}

			parent := &MerkleNode{
				Hash:  hashPair(left.Hash, right.Hash),
				Left:  left,
				Right: right,
			}
			parents = append(parents, parent)
		}

		// Update index for next level
		index = index / 2
		nodes = parents
	}

	return proof
}

// VerifyProof verifies a Merkle proof.
func VerifyProof(entryHash, rootHash string, proof []ProofNode) bool {
	currentHash := entryHash

	for _, node := range proof {
		if node.Position == "left" {
			currentHash = hashPair(node.Hash, currentHash)
		} else {
			currentHash = hashPair(currentHash, node.Hash)
		}
	}

	return currentHash == rootHash
}

// ChainVerifier verifies the integrity of an audit trail chain.
type ChainVerifier struct{}

// NewChainVerifier creates a new chain verifier.
func NewChainVerifier() *ChainVerifier {
	return &ChainVerifier{}
}

// VerifyChain verifies the chain of custody for a list of entries.
func (cv *ChainVerifier) VerifyChain(entries []*Entry) *ChainVerificationResult {
	result := &ChainVerificationResult{
		Valid:  true,
		Errors: make([]ChainError, 0),
	}

	if len(entries) == 0 {
		return result
	}

	previousHash := ""

	for i, entry := range entries {
		// Verify chain linkage
		if entry.PreviousHash != previousHash {
			result.Valid = false
			result.Errors = append(result.Errors, ChainError{
				Index:   i,
				Type:    "chain_break",
				Message: fmt.Sprintf("expected previous hash %s, got %s", previousHash, entry.PreviousHash),
			})
		}

		// Verify hash integrity
		expectedHash := ComputeEntryHash(entry)
		if entry.Hash != expectedHash {
			result.Valid = false
			result.Errors = append(result.Errors, ChainError{
				Index:   i,
				Type:    "hash_mismatch",
				Message: fmt.Sprintf("expected hash %s, got %s", expectedHash, entry.Hash),
			})
		}

		previousHash = entry.Hash
	}

	result.EntriesVerified = len(entries)
	return result
}

// ChainVerificationResult contains the result of chain verification.
type ChainVerificationResult struct {
	Valid           bool         `json:"valid"`
	EntriesVerified int          `json:"entries_verified"`
	Errors          []ChainError `json:"errors,omitempty"`
}

// ChainError represents a chain verification error.
type ChainError struct {
	Index   int    `json:"index"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

// HashDocument creates a hash of an arbitrary document for audit purposes.
func HashDocument(doc interface{}) (string, error) {
	data, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}
