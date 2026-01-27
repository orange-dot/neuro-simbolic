// Package metrics provides quantitative evaluation of proof improvements.
package metrics

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// ComplexityCalculator computes complexity metrics for IR documents.
type ComplexityCalculator struct{}

// NewComplexityCalculator creates a new complexity calculator.
func NewComplexityCalculator() *ComplexityCalculator {
	return &ComplexityCalculator{}
}

// CalculateIRComplexity computes a complexity score for an IR expression.
// The score is based on AST depth and node count.
func (c *ComplexityCalculator) CalculateIRComplexity(irJSON []byte) int {
	if len(irJSON) == 0 {
		return 0
	}

	var data interface{}
	if err := json.Unmarshal(irJSON, &data); err != nil {
		return 0
	}

	depth, nodes := c.measureJSON(data, 0)
	// Complexity = nodes + depth bonus
	return nodes + depth*2
}

// measureJSON recursively measures JSON structure depth and node count.
func (c *ComplexityCalculator) measureJSON(data interface{}, depth int) (maxDepth, nodeCount int) {
	maxDepth = depth
	nodeCount = 1

	switch v := data.(type) {
	case map[string]interface{}:
		for _, val := range v {
			childDepth, childNodes := c.measureJSON(val, depth+1)
			if childDepth > maxDepth {
				maxDepth = childDepth
			}
			nodeCount += childNodes
		}
	case []interface{}:
		for _, val := range v {
			childDepth, childNodes := c.measureJSON(val, depth+1)
			if childDepth > maxDepth {
				maxDepth = childDepth
			}
			nodeCount += childNodes
		}
	}

	return maxDepth, nodeCount
}

// HashIR computes a SHA256 hash of the IR document.
func HashIR(irJSON []byte) string {
	hash := sha256.Sum256(irJSON)
	return hex.EncodeToString(hash[:])
}

// HashIRShort returns the first 16 characters of the IR hash.
func HashIRShort(irJSON []byte) string {
	full := HashIR(irJSON)
	if len(full) > 16 {
		return full[:16]
	}
	return full
}
