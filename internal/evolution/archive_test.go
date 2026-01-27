package evolution

import (
	"testing"
)

func TestNewArchive(t *testing.T) {
	archive := NewArchive(100, 5)

	if archive.MaxPopulation != 100 {
		t.Errorf("MaxPopulation: expected 100, got %d", archive.MaxPopulation)
	}
	if archive.ElitePerNiche != 5 {
		t.Errorf("ElitePerNiche: expected 5, got %d", archive.ElitePerNiche)
	}
	if len(archive.Population) != 0 {
		t.Error("Population should be empty initially")
	}
	if len(archive.Niches) != 0 {
		t.Error("Niches should be empty initially")
	}
}

func TestArchiveAdd(t *testing.T) {
	archive := NewArchive(100, 5)

	v := NewVariant("v1", 0)
	v.Fitness = &VerifiedFitness{
		ProofSuccessRate:   0.5,
		AvgProofComplexity: 50,
		NoveltyScore:       0.3,
		VerifiedUtility:    0.5,
	}

	err := archive.Add(v)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Check it was added
	if len(archive.Population) != 1 {
		t.Errorf("Population size: expected 1, got %d", len(archive.Population))
	}
	if archive.Get("v1") == nil {
		t.Error("Should be able to retrieve added variant")
	}
	if archive.BestVariant == nil || archive.BestVariant.ID != "v1" {
		t.Error("BestVariant should be set")
	}
}

func TestArchiveAddNoID(t *testing.T) {
	archive := NewArchive(100, 5)

	v := NewVariant("", 0) // Empty ID

	err := archive.Add(v)
	if err == nil {
		t.Error("Should fail with empty ID")
	}
}

func TestArchiveNiches(t *testing.T) {
	archive := NewArchive(100, 3)

	// Add variants with different fitness profiles
	for i := 0; i < 10; i++ {
		v := NewVariant("v"+string(rune('0'+i)), 0)
		v.Fitness = &VerifiedFitness{
			ProofSuccessRate:   float64(i) / 10.0,
			AvgProofComplexity: float64(i * 10),
			NoveltyScore:       float64(i) / 20.0,
			VerifiedUtility:    float64(i) / 10.0,
		}
		archive.Add(v)
	}

	// Should have created multiple niches
	niches := archive.GetNiches()
	if len(niches) == 0 {
		t.Error("Should have created niches")
	}

	// Each niche should have variants
	for _, nid := range niches {
		variants := archive.GetByNiche(nid)
		if len(variants) == 0 {
			t.Errorf("Niche %s should have variants", nid)
		}
	}
}

func TestArchiveElites(t *testing.T) {
	archive := NewArchive(100, 5)

	// Add variants with different fitness
	for i := 0; i < 10; i++ {
		v := NewVariant("v"+string(rune('0'+i)), 0)
		v.Fitness = &VerifiedFitness{
			VerifiedUtility: float64(i) / 10.0,
		}
		archive.Add(v)
	}

	// Get top 3 elites
	elites := archive.GetElites(3)
	if len(elites) != 3 {
		t.Errorf("Expected 3 elites, got %d", len(elites))
	}

	// Should be sorted by fitness (descending)
	for i := 1; i < len(elites); i++ {
		if elites[i].Fitness.VerifiedUtility > elites[i-1].Fitness.VerifiedUtility {
			t.Error("Elites should be sorted by fitness descending")
		}
	}
}

func TestArchivePopulationLimit(t *testing.T) {
	archive := NewArchive(10, 3) // Small limit

	// Add more than the limit
	for i := 0; i < 20; i++ {
		v := NewVariant("v"+string(rune('a'+i)), 0)
		v.Fitness = &VerifiedFitness{
			ProofSuccessRate:   float64(i) / 20.0,
			AvgProofComplexity: 50,
			NoveltyScore:       0.5,
			VerifiedUtility:    float64(i) / 20.0,
		}
		archive.Add(v)
	}

	// Population should not exceed limit
	if len(archive.Population) > archive.MaxPopulation {
		t.Errorf("Population %d exceeds limit %d",
			len(archive.Population), archive.MaxPopulation)
	}
}

func TestArchiveGetAll(t *testing.T) {
	archive := NewArchive(100, 5)

	for i := 0; i < 5; i++ {
		v := NewVariant("v"+string(rune('0'+i)), 0)
		v.Fitness = &VerifiedFitness{VerifiedUtility: float64(i) / 10.0}
		archive.Add(v)
	}

	all := archive.GetAll()
	if len(all) != 5 {
		t.Errorf("Expected 5 variants, got %d", len(all))
	}
}

func TestArchiveGeneration(t *testing.T) {
	archive := NewArchive(100, 5)

	if archive.GetGeneration() != 0 {
		t.Error("Initial generation should be 0")
	}

	archive.NextGeneration()
	if archive.GetGeneration() != 1 {
		t.Error("Generation should be 1 after NextGeneration")
	}

	archive.NextGeneration()
	archive.NextGeneration()
	if archive.GetGeneration() != 3 {
		t.Errorf("Generation should be 3, got %d", archive.GetGeneration())
	}
}

func TestArchiveStats(t *testing.T) {
	archive := NewArchive(100, 5)

	for i := 0; i < 5; i++ {
		v := NewVariant("v"+string(rune('0'+i)), 0)
		v.Fitness = &VerifiedFitness{
			VerifiedUtility: float64(i+1) / 5.0, // 0.2, 0.4, 0.6, 0.8, 1.0
		}
		archive.Add(v)
	}

	stats := archive.GetStats()

	if stats.PopulationSize != 5 {
		t.Errorf("PopulationSize: expected 5, got %d", stats.PopulationSize)
	}
	if stats.TotalArchived != 5 {
		t.Errorf("TotalArchived: expected 5, got %d", stats.TotalArchived)
	}
	if stats.BestFitness < 0.99 || stats.BestFitness > 1.01 {
		t.Errorf("BestFitness: expected ~1.0, got %f", stats.BestFitness)
	}
	// Average of 0.2, 0.4, 0.6, 0.8, 1.0 = 0.6
	if stats.AverageFitness < 0.55 || stats.AverageFitness > 0.65 {
		t.Errorf("AverageFitness: expected ~0.6, got %f", stats.AverageFitness)
	}
}

func TestArchiveBestTracking(t *testing.T) {
	archive := NewArchive(100, 5)

	// Add variant with low fitness
	v1 := NewVariant("v1", 0)
	v1.Fitness = &VerifiedFitness{VerifiedUtility: 0.3}
	archive.Add(v1)

	if archive.BestVariant.ID != "v1" {
		t.Error("Best should be v1")
	}

	// Add variant with higher fitness
	v2 := NewVariant("v2", 0)
	v2.Fitness = &VerifiedFitness{VerifiedUtility: 0.8}
	archive.Add(v2)

	if archive.BestVariant.ID != "v2" {
		t.Error("Best should be v2 now")
	}

	// Add variant with lower fitness - best should stay v2
	v3 := NewVariant("v3", 0)
	v3.Fitness = &VerifiedFitness{VerifiedUtility: 0.5}
	archive.Add(v3)

	if archive.BestVariant.ID != "v2" {
		t.Error("Best should still be v2")
	}
}

func TestArchiveJSON(t *testing.T) {
	archive := NewArchive(100, 5)

	v := NewVariant("v1", 3)
	v.Fitness = &VerifiedFitness{VerifiedUtility: 0.7}
	archive.Add(v)
	archive.NextGeneration()

	data, err := archive.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("JSON should not be empty")
	}

	// JSON should contain variant ID
	if !containsString(string(data), "v1") {
		t.Error("JSON should contain variant ID")
	}
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
