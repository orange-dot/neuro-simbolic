// Package cache provides LRU caching for proof results.
package cache

import (
	"encoding/json"
	"strings"

	"github.com/neurosymbolic/validator/internal/knowledge"
)

// SimilarityHint provides information about a similar cached proof.
type SimilarityHint struct {
	// OriginalKey is the cache key of the similar entry.
	OriginalKey string `json:"original_key"`

	// Similarity is the similarity score (0.0 to 1.0).
	Similarity float64 `json:"similarity"`

	// ProofTactics are the tactics used in the similar proof.
	ProofTactics []string `json:"proof_tactics,omitempty"`

	// Success indicates if the similar proof succeeded.
	Success bool `json:"success"`

	// SpecName is the name of the similar spec.
	SpecName string `json:"spec_name,omitempty"`
}

// SimilarityCache extends Cache with semantic similarity lookup.
type SimilarityCache struct {
	*PersistentCache
	graph     *knowledge.GraphStore
	query     *knowledge.Query
	threshold float64
}

// SimilarityCacheConfig holds configuration for similarity cache.
type SimilarityCacheConfig struct {
	Capacity  int
	CachePath string
	Graph     *knowledge.GraphStore
	Threshold float64 // Similarity threshold (0.0 to 1.0), default 0.85
}

// NewSimilarityCache creates a cache with semantic similarity support.
func NewSimilarityCache(cfg SimilarityCacheConfig) (*SimilarityCache, error) {
	pc, err := NewPersistent(cfg.Capacity, cfg.CachePath)
	if err != nil {
		return nil, err
	}

	threshold := cfg.Threshold
	if threshold <= 0 {
		threshold = 0.85
	}

	sc := &SimilarityCache{
		PersistentCache: pc,
		graph:           cfg.Graph,
		threshold:       threshold,
	}

	if cfg.Graph != nil {
		sc.query = knowledge.NewQuery(cfg.Graph)
	}

	return sc, nil
}

// GetWithSimilarity tries exact match first, then similarity search.
// Returns the cached entry (if exact match) and a similarity hint (if similar found).
func (sc *SimilarityCache) GetWithSimilarity(irJSON []byte) (*Entry, *SimilarityHint) {
	key := ComputeKey(irJSON)

	// Try exact match first
	if entry := sc.Get(key); entry != nil {
		return entry, nil
	}

	// No exact match - try similarity search
	hint := sc.findSimilar(irJSON)
	return nil, hint
}

// findSimilar searches for similar proofs in the knowledge graph.
func (sc *SimilarityCache) findSimilar(irJSON []byte) *SimilarityHint {
	if sc.query == nil {
		return nil
	}

	// Parse IR to extract spec content
	var doc struct {
		Spec struct {
			Name   string          `json:"name"`
			State  string          `json:"state"`
			Inv    json.RawMessage `json:"inv"`
			Goal   json.RawMessage `json:"goal"`
			Step   json.RawMessage `json:"step"`
			Metric json.RawMessage `json:"metric"`
		} `json:"spec"`
	}

	if err := json.Unmarshal(irJSON, &doc); err != nil {
		return nil
	}

	specContent := &knowledge.SpecContent{
		State:  doc.Spec.State,
		Inv:    doc.Spec.Inv,
		Goal:   doc.Spec.Goal,
		Step:   doc.Spec.Step,
		Metric: doc.Spec.Metric,
	}

	// Find similar proofs
	results := sc.query.FindProofsForSpec(specContent, 5)
	if len(results) == 0 {
		return nil
	}

	// Check if best match exceeds threshold
	best := results[0]
	if best.Score < sc.threshold {
		return nil
	}

	// Extract proof content
	var proofContent knowledge.ProofContent
	if err := best.Node.GetContent(&proofContent); err != nil {
		return nil
	}

	// Only return hint if the proof was successful
	if !proofContent.Success {
		// Try next best results
		for _, result := range results[1:] {
			if result.Score < sc.threshold {
				break
			}
			var pc knowledge.ProofContent
			if err := result.Node.GetContent(&pc); err != nil {
				continue
			}
			if pc.Success {
				return &SimilarityHint{
					OriginalKey:  result.Node.ID,
					Similarity:   result.Score,
					ProofTactics: pc.Tactics,
					Success:      true,
					SpecName:     specNameFromMatch(result.MatchReason),
				}
			}
		}
		return nil
	}

	return &SimilarityHint{
		OriginalKey:  best.Node.ID,
		Similarity:   best.Score,
		ProofTactics: proofContent.Tactics,
		Success:      true,
		SpecName:     specNameFromMatch(best.MatchReason),
	}
}

func specNameFromMatch(match string) string {
	const prefix = "proves similar spec: "
	if strings.HasPrefix(match, prefix) {
		return strings.TrimPrefix(match, prefix)
	}
	return ""
}

// SetThreshold updates the similarity threshold.
func (sc *SimilarityCache) SetThreshold(threshold float64) {
	if threshold > 0 && threshold <= 1.0 {
		sc.threshold = threshold
	}
}

// Threshold returns the current similarity threshold.
func (sc *SimilarityCache) Threshold() float64 {
	return sc.threshold
}

// SetGraph sets or updates the knowledge graph.
func (sc *SimilarityCache) SetGraph(graph *knowledge.GraphStore) {
	sc.graph = graph
	if graph != nil {
		sc.query = knowledge.NewQuery(graph)
	} else {
		sc.query = nil
	}
}

// HasGraph returns true if a knowledge graph is configured.
func (sc *SimilarityCache) HasGraph() bool {
	return sc.graph != nil
}

// Graph returns the underlying knowledge graph store.
// Returns nil if no graph is configured.
func (sc *SimilarityCache) Graph() *knowledge.GraphStore {
	return sc.graph
}
