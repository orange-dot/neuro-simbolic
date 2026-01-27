package evolution

import (
	"encoding/json"
	"fmt"
	"time"
)

// LineageTracker tracks genealogy of variants.
type LineageTracker struct {
	// Records maps variant ID to lineage record
	Records map[string]*LineageRecord

	// Generations organizes variants by generation
	Generations map[int][]string

	// FamilyTrees tracks parent-child relationships
	FamilyTrees map[string]*FamilyNode
}

// LineageRecord stores genealogy information for a single variant.
type LineageRecord struct {
	VariantID    string    `json:"variant_id"`
	Generation   int       `json:"generation"`
	ParentIDs    []string  `json:"parent_ids"`
	ChildIDs     []string  `json:"child_ids"`
	Mutations    []string  `json:"mutations"`
	Fitness      float64   `json:"fitness"`
	NovelProofs  int       `json:"novel_proofs"`
	CreatedAt    time.Time `json:"created_at"`
	IsElite      bool      `json:"is_elite"`
	SurvivedGens int       `json:"survived_gens"`
}

// FamilyNode represents a node in the family tree.
type FamilyNode struct {
	ID       string
	Parents  []*FamilyNode
	Children []*FamilyNode
	Depth    int
}

// NewLineageTracker creates a new lineage tracker.
func NewLineageTracker() *LineageTracker {
	return &LineageTracker{
		Records:     make(map[string]*LineageRecord),
		Generations: make(map[int][]string),
		FamilyTrees: make(map[string]*FamilyNode),
	}
}

// Record adds a variant to the lineage.
func (lt *LineageTracker) Record(v *AgentVariant) {
	record := &LineageRecord{
		VariantID:  v.ID,
		Generation: v.Generation,
		ParentIDs:  v.ParentIDs,
		ChildIDs:   make([]string, 0),
		Mutations:  make([]string, 0),
		CreatedAt:  time.Now(),
	}

	// Extract mutation descriptions
	for _, m := range v.MutationLog {
		record.Mutations = append(record.Mutations, m.Description)
	}

	// Set fitness if evaluated
	if v.Fitness != nil {
		record.Fitness = v.Fitness.VerifiedUtility
		record.NovelProofs = len(v.Fitness.CapabilityProofs)
	}

	lt.Records[v.ID] = record

	// Add to generation list
	lt.Generations[v.Generation] = append(lt.Generations[v.Generation], v.ID)

	// Update parent records with child
	for _, pid := range v.ParentIDs {
		if parent, ok := lt.Records[pid]; ok {
			parent.ChildIDs = append(parent.ChildIDs, v.ID)
		}
	}

	// Build family tree node
	node := &FamilyNode{
		ID:       v.ID,
		Parents:  make([]*FamilyNode, 0),
		Children: make([]*FamilyNode, 0),
		Depth:    v.Generation,
	}

	for _, pid := range v.ParentIDs {
		if parentNode, ok := lt.FamilyTrees[pid]; ok {
			node.Parents = append(node.Parents, parentNode)
			parentNode.Children = append(parentNode.Children, node)
		}
	}

	lt.FamilyTrees[v.ID] = node
}

// GetAncestors returns all ancestors of a variant.
func (lt *LineageTracker) GetAncestors(variantID string) []*LineageRecord {
	ancestors := make([]*LineageRecord, 0)
	visited := make(map[string]bool)

	var collect func(id string)
	collect = func(id string) {
		record, ok := lt.Records[id]
		if !ok || visited[id] {
			return
		}
		visited[id] = true
		ancestors = append(ancestors, record)
		for _, pid := range record.ParentIDs {
			collect(pid)
		}
	}

	if record, ok := lt.Records[variantID]; ok {
		for _, pid := range record.ParentIDs {
			collect(pid)
		}
	}

	return ancestors
}

// GetDescendants returns all descendants of a variant.
func (lt *LineageTracker) GetDescendants(variantID string) []*LineageRecord {
	descendants := make([]*LineageRecord, 0)
	visited := make(map[string]bool)

	var collect func(id string)
	collect = func(id string) {
		record, ok := lt.Records[id]
		if !ok || visited[id] {
			return
		}
		visited[id] = true
		descendants = append(descendants, record)
		for _, cid := range record.ChildIDs {
			collect(cid)
		}
	}

	if record, ok := lt.Records[variantID]; ok {
		for _, cid := range record.ChildIDs {
			collect(cid)
		}
	}

	return descendants
}

// GetLineagePath returns the path from a variant to its root ancestor.
func (lt *LineageTracker) GetLineagePath(variantID string) []string {
	path := make([]string, 0)

	current := variantID
	visited := make(map[string]bool)

	for current != "" && !visited[current] {
		visited[current] = true
		path = append(path, current)

		record, ok := lt.Records[current]
		if !ok || len(record.ParentIDs) == 0 {
			break
		}
		current = record.ParentIDs[0] // Follow first parent
	}

	return path
}

// GetGeneration returns all variants in a generation.
func (lt *LineageTracker) GetGeneration(gen int) []*LineageRecord {
	ids, ok := lt.Generations[gen]
	if !ok {
		return nil
	}

	records := make([]*LineageRecord, 0, len(ids))
	for _, id := range ids {
		if record, ok := lt.Records[id]; ok {
			records = append(records, record)
		}
	}
	return records
}

// MarkElite marks a variant as elite.
func (lt *LineageTracker) MarkElite(variantID string) {
	if record, ok := lt.Records[variantID]; ok {
		record.IsElite = true
	}
}

// UpdateSurvival updates how many generations a variant has survived.
func (lt *LineageTracker) UpdateSurvival(variantID string, currentGen int) {
	if record, ok := lt.Records[variantID]; ok {
		record.SurvivedGens = currentGen - record.Generation
	}
}

// GetEliteLineage returns all elite variants and their lineage.
func (lt *LineageTracker) GetEliteLineage() []*LineageRecord {
	elites := make([]*LineageRecord, 0)
	for _, record := range lt.Records {
		if record.IsElite {
			elites = append(elites, record)
		}
	}
	return elites
}

// ComputeLineageDepth returns the maximum depth of the family tree.
func (lt *LineageTracker) ComputeLineageDepth() int {
	maxDepth := 0
	for _, node := range lt.FamilyTrees {
		if node.Depth > maxDepth {
			maxDepth = node.Depth
		}
	}
	return maxDepth
}

// GetStatistics returns lineage statistics.
func (lt *LineageTracker) GetStatistics() *LineageStatistics {
	stats := &LineageStatistics{
		TotalVariants:     len(lt.Records),
		TotalGenerations:  len(lt.Generations),
		MaxLineageDepth:   lt.ComputeLineageDepth(),
		EliteCount:        0,
		AvgSurvivalGens:   0,
		AvgChildrenCount:  0,
		FounderCount:      0,
		ExtinctLineages:   0,
	}

	totalSurvival := 0
	totalChildren := 0

	for _, record := range lt.Records {
		if record.IsElite {
			stats.EliteCount++
		}
		totalSurvival += record.SurvivedGens
		totalChildren += len(record.ChildIDs)

		// Founder = no parents
		if len(record.ParentIDs) == 0 {
			stats.FounderCount++
		}

		// Extinct = no children in later generations
		if len(record.ChildIDs) == 0 && record.Generation < stats.TotalGenerations-1 {
			stats.ExtinctLineages++
		}
	}

	if stats.TotalVariants > 0 {
		stats.AvgSurvivalGens = float64(totalSurvival) / float64(stats.TotalVariants)
		stats.AvgChildrenCount = float64(totalChildren) / float64(stats.TotalVariants)
	}

	return stats
}

// LineageStatistics summarizes lineage information.
type LineageStatistics struct {
	TotalVariants    int     `json:"total_variants"`
	TotalGenerations int     `json:"total_generations"`
	MaxLineageDepth  int     `json:"max_lineage_depth"`
	EliteCount       int     `json:"elite_count"`
	AvgSurvivalGens  float64 `json:"avg_survival_gens"`
	AvgChildrenCount float64 `json:"avg_children_count"`
	FounderCount     int     `json:"founder_count"`
	ExtinctLineages  int     `json:"extinct_lineages"`
}

// ToJSON serializes the lineage tracker.
func (lt *LineageTracker) ToJSON() (json.RawMessage, error) {
	return json.Marshal(struct {
		Records     map[string]*LineageRecord `json:"records"`
		Generations map[int][]string          `json:"generations"`
		Statistics  *LineageStatistics        `json:"statistics"`
	}{
		Records:     lt.Records,
		Generations: lt.Generations,
		Statistics:  lt.GetStatistics(),
	})
}

// PrintTree prints a visual representation of a variant's lineage.
func (lt *LineageTracker) PrintTree(variantID string) string {
	node, ok := lt.FamilyTrees[variantID]
	if !ok {
		return fmt.Sprintf("Variant %s not found", variantID)
	}

	var sb string
	var printNode func(n *FamilyNode, prefix string, isLast bool)
	printNode = func(n *FamilyNode, prefix string, isLast bool) {
		connector := "├── "
		if isLast {
			connector = "└── "
		}
		if prefix == "" {
			sb += fmt.Sprintf("%s (gen %d)\n", n.ID, n.Depth)
		} else {
			sb += fmt.Sprintf("%s%s%s (gen %d)\n", prefix, connector, n.ID, n.Depth)
		}

		newPrefix := prefix
		if isLast {
			newPrefix += "    "
		} else {
			newPrefix += "│   "
		}

		for i, child := range n.Children {
			printNode(child, newPrefix, i == len(n.Children)-1)
		}
	}

	printNode(node, "", true)
	return sb
}
