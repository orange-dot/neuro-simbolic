// Package knowledge provides a knowledge graph for proof reuse and semantic retrieval.
package knowledge

import (
	"math"
	"sort"
	"strings"
)

// Query provides query capabilities for the knowledge graph.
type Query struct {
	store *GraphStore
}

// NewQuery creates a new query interface for a graph store.
func NewQuery(store *GraphStore) *Query {
	return &Query{store: store}
}

// FindSimilarSpecs finds specs similar to the given spec content.
func (q *Query) FindSimilarSpecs(content *SpecContent, limit int) []QueryResult {
	specs := q.store.FindNodesByType(NodeSpec)
	var results []QueryResult

	for _, node := range specs {
		var nodeContent SpecContent
		if err := node.GetContent(&nodeContent); err != nil {
			continue
		}

		score := q.computeSpecSimilarity(content, &nodeContent)
		if score > 0 {
			results = append(results, QueryResult{
				Node:        node,
				Score:       score,
				MatchReason: "content similarity",
			})
		}
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// FindProofsForSpec finds successful proofs for specs similar to the given one.
func (q *Query) FindProofsForSpec(specContent *SpecContent, limit int) []QueryResult {
	// First find similar specs
	similarSpecs := q.FindSimilarSpecs(specContent, limit*2)

	var results []QueryResult
	seen := make(map[string]bool)

	for _, specResult := range similarSpecs {
		// Find proofs that prove this spec
		edges := q.store.GetIncomingEdges(specResult.Node.ID)
		for _, edge := range edges {
			if edge.Type != EdgeProves {
				continue
			}

			proofNode := q.store.GetNode(edge.FromID)
			if proofNode == nil || proofNode.Type != NodeProof {
				continue
			}

			var proofContent ProofContent
			if err := proofNode.GetContent(&proofContent); err != nil {
				continue
			}

			// Only include successful proofs
			if !proofContent.Success {
				continue
			}

			if seen[proofNode.ID] {
				continue
			}
			seen[proofNode.ID] = true

			results = append(results, QueryResult{
				Node:        proofNode,
				Score:       specResult.Score * edge.Weight,
				MatchReason: "proves similar spec: " + specResult.Node.Name,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// FindReusableLemmas finds lemmas that might be useful for a given spec.
func (q *Query) FindReusableLemmas(specContent *SpecContent, limit int) []QueryResult {
	lemmas := q.store.FindNodesByType(NodeLemma)
	var results []QueryResult

	for _, lemma := range lemmas {
		var lemmaContent LemmaContent
		if err := lemma.GetContent(&lemmaContent); err != nil {
			continue
		}

		// Check domain compatibility
		if len(lemmaContent.Domains) > 0 && !q.domainMatches(specContent.State, lemmaContent.Domains) {
			continue
		}

		// Score based on keyword matching
		score := q.computeLemmaRelevance(specContent, &lemmaContent)
		if score > 0 {
			results = append(results, QueryResult{
				Node:        lemma,
				Score:       score,
				MatchReason: "domain and keyword match",
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// FindDerivedCandidates finds candidates derived from a given candidate.
func (q *Query) FindDerivedCandidates(candidateID string) []*Node {
	var derived []*Node

	edges := q.store.GetOutgoingEdges(candidateID)
	for _, edge := range edges {
		if edge.Type == EdgeDerivedFrom {
			if node := q.store.GetNode(edge.ToID); node != nil {
				derived = append(derived, node)
			}
		}
	}

	// Also check reverse (nodes derived from this one)
	edges = q.store.GetIncomingEdges(candidateID)
	for _, edge := range edges {
		if edge.Type == EdgeDerivedFrom {
			if node := q.store.GetNode(edge.FromID); node != nil {
				derived = append(derived, node)
			}
		}
	}

	return derived
}

// FindGeneralizations finds more general specs/lemmas.
func (q *Query) FindGeneralizations(nodeID string, limit int) []QueryResult {
	var results []QueryResult

	// Follow generalizes edges
	edges := q.store.GetOutgoingEdges(nodeID)
	for _, edge := range edges {
		if edge.Type == EdgeGeneralizes {
			if node := q.store.GetNode(edge.ToID); node != nil {
				results = append(results, QueryResult{
					Node:        node,
					Score:       edge.Weight,
					MatchReason: "direct generalization",
				})
			}
		}
	}

	// Also check transitive generalizations (one level)
	for _, edge := range edges {
		if edge.Type == EdgeGeneralizes {
			transitiveEdges := q.store.GetOutgoingEdges(edge.ToID)
			for _, te := range transitiveEdges {
				if te.Type == EdgeGeneralizes {
					if node := q.store.GetNode(te.ToID); node != nil {
						results = append(results, QueryResult{
							Node:        node,
							Score:       edge.Weight * te.Weight * 0.8, // Discount transitive
							MatchReason: "transitive generalization",
						})
					}
				}
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// TraverseDependencies returns all nodes that a given node depends on.
func (q *Query) TraverseDependencies(nodeID string, maxDepth int) []*Node {
	visited := make(map[string]bool)
	var result []*Node

	q.traverseDepsRecursive(nodeID, 0, maxDepth, visited, &result)

	return result
}

func (q *Query) traverseDepsRecursive(nodeID string, depth, maxDepth int, visited map[string]bool, result *[]*Node) {
	if depth > maxDepth || visited[nodeID] {
		return
	}
	visited[nodeID] = true

	edges := q.store.GetOutgoingEdges(nodeID)
	for _, edge := range edges {
		if edge.Type == EdgeDependsOn || edge.Type == EdgeUses {
			if node := q.store.GetNode(edge.ToID); node != nil {
				*result = append(*result, node)
				q.traverseDepsRecursive(edge.ToID, depth+1, maxDepth, visited, result)
			}
		}
	}
}

// SemanticSearch performs semantic search if embeddings are available.
func (q *Query) SemanticSearch(queryEmbedding []float64, nodeType NodeType, limit int) []QueryResult {
	var results []QueryResult

	nodes := q.store.FindNodesByType(nodeType)
	for _, node := range nodes {
		if len(node.Embedding) == 0 {
			continue
		}

		score := cosineSimilarity(queryEmbedding, node.Embedding)
		results = append(results, QueryResult{
			Node:        node,
			Score:       score,
			MatchReason: "embedding similarity",
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// computeSpecSimilarity computes similarity between two specs.
func (q *Query) computeSpecSimilarity(a, b *SpecContent) float64 {
	score := 0.0

	// State type match (high weight)
	if a.State == b.State {
		score += 0.4
	}

	// IR structure similarity
	invSim := jsonSimilarity(a.Inv, b.Inv)
	goalSim := jsonSimilarity(a.Goal, b.Goal)
	stepSim := jsonSimilarity(a.Step, b.Step)
	metricSim := jsonSimilarity(a.Metric, b.Metric)

	score += 0.15 * invSim
	score += 0.2 * goalSim
	score += 0.15 * stepSim
	score += 0.1 * metricSim

	return score
}

// computeLemmaRelevance computes how relevant a lemma is for a spec.
func (q *Query) computeLemmaRelevance(spec *SpecContent, lemma *LemmaContent) float64 {
	score := 0.0

	// Check if lemma statement contains relevant keywords
	statement := strings.ToLower(lemma.Statement)

	keywords := q.extractKeywords(spec)
	for _, kw := range keywords {
		if strings.Contains(statement, kw) {
			score += 0.2
		}
	}

	return math.Min(score, 1.0)
}

// extractKeywords extracts relevant keywords from a spec.
func (q *Query) extractKeywords(spec *SpecContent) []string {
	keywords := []string{strings.ToLower(spec.State)}

	// Could be extended to parse IR and extract function names, etc.
	return keywords
}

// domainMatches checks if a state type matches any of the domains.
func (q *Query) domainMatches(stateType string, domains []string) bool {
	stateType = strings.ToLower(stateType)
	for _, domain := range domains {
		if strings.ToLower(domain) == stateType {
			return true
		}
		// Handle common aliases
		if stateType == "nat" && (domain == "natural" || domain == "arithmetic") {
			return true
		}
	}
	return false
}

// jsonSimilarity computes a simple similarity between two JSON values.
func jsonSimilarity(a, b []byte) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}

	// Simple string-based similarity
	strA := string(a)
	strB := string(b)

	if strA == strB {
		return 1.0
	}

	// Jaccard similarity on tokens
	tokensA := tokenize(strA)
	tokensB := tokenize(strB)

	if len(tokensA) == 0 || len(tokensB) == 0 {
		return 0.0
	}

	setA := make(map[string]bool)
	for _, t := range tokensA {
		setA[t] = true
	}

	intersection := 0
	for _, t := range tokensB {
		if setA[t] {
			intersection++
		}
	}

	union := len(tokensA) + len(tokensB) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// tokenize splits a string into tokens.
func tokenize(s string) []string {
	// Simple tokenization - split on non-alphanumeric
	var tokens []string
	var current strings.Builder

	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			current.WriteRune(c)
		} else if current.Len() > 0 {
			tokens = append(tokens, strings.ToLower(current.String()))
			current.Reset()
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, strings.ToLower(current.String()))
	}

	return tokens
}

// cosineSimilarity computes cosine similarity between two vectors.
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
