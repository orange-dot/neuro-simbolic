// Package store provides artifact storage using JSON files.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Store manages proof artifacts using JSON files.
type Store struct {
	Dir string
}

// New creates a new store.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating store directory: %w", err)
	}
	return &Store{Dir: dir}, nil
}

// Artifact represents a stored proof artifact.
type Artifact struct {
	ID            string        `json:"id"`
	SpecName      string        `json:"spec_name"`
	CandidateName string        `json:"candidate_name"`
	ProofName     string        `json:"proof_name"`
	Success       bool          `json:"success"`
	Timestamp     time.Time     `json:"timestamp"`
	Duration      time.Duration `json:"duration"`
	ErrorMessage  string        `json:"error_message,omitempty"`

	// Metrics holds quantitative measurements for the proof attempt.
	Metrics *MetricData `json:"metrics,omitempty"`

	// IRHash is the SHA256 hash of the IR document.
	IRHash string `json:"ir_hash,omitempty"`
}

// MetricData stores metrics inline in artifacts (subset of metrics.MetricReport).
type MetricData struct {
	DurationMs   int64              `json:"duration_ms"`
	ProofSteps   int                `json:"proof_steps"`
	Complexity   int                `json:"complexity"`
	ReuseRatio   float64            `json:"reuse_ratio"`
	ErrorCount   int                `json:"error_count"`
	WarningCount int                `json:"warning_count"`
	Additional   map[string]float64 `json:"additional,omitempty"`
}

// Save stores an artifact and returns its ID.
func (s *Store) Save(a Artifact) (string, error) {
	// Generate content-based ID
	content := fmt.Sprintf("%s:%s:%s:%v:%s",
		a.SpecName, a.CandidateName, a.ProofName,
		a.Timestamp.Unix(), a.ErrorMessage)
	hash := sha256.Sum256([]byte(content))
	a.ID = hex.EncodeToString(hash[:8]) // First 8 bytes = 16 hex chars

	// Serialize to JSON
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshaling artifact: %w", err)
	}

	// Write atomically
	path := filepath.Join(s.Dir, a.ID+".json")
	tmpPath := path + ".tmp"

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return "", fmt.Errorf("writing artifact: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("renaming artifact: %w", err)
	}

	return a.ID, nil
}

// Load retrieves an artifact by ID.
func (s *Store) Load(id string) (*Artifact, error) {
	path := filepath.Join(s.Dir, id+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading artifact: %w", err)
	}

	var a Artifact
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("parsing artifact: %w", err)
	}

	return &a, nil
}

// List returns all artifact IDs.
func (s *Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, fmt.Errorf("listing artifacts: %w", err)
	}

	var ids []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			ids = append(ids, e.Name()[:len(e.Name())-5]) // Remove .json
		}
	}

	return ids, nil
}

// FindBySpec returns artifacts for a given spec name.
func (s *Store) FindBySpec(specName string) ([]*Artifact, error) {
	ids, err := s.List()
	if err != nil {
		return nil, err
	}

	var artifacts []*Artifact
	for _, id := range ids {
		a, err := s.Load(id)
		if err != nil {
			continue // Skip corrupted artifacts
		}
		if a.SpecName == specName {
			artifacts = append(artifacts, a)
		}
	}

	return artifacts, nil
}

// Delete removes an artifact.
func (s *Store) Delete(id string) error {
	path := filepath.Join(s.Dir, id+".json")
	return os.Remove(path)
}

// FindByIRHash returns artifacts with a matching IR hash.
func (s *Store) FindByIRHash(irHash string) ([]*Artifact, error) {
	ids, err := s.List()
	if err != nil {
		return nil, err
	}

	var artifacts []*Artifact
	for _, id := range ids {
		a, err := s.Load(id)
		if err != nil {
			continue
		}
		if a.IRHash == irHash {
			artifacts = append(artifacts, a)
		}
	}

	return artifacts, nil
}

// GetLatestSuccessful returns the most recent successful artifact for a spec.
func (s *Store) GetLatestSuccessful(specName string) (*Artifact, error) {
	artifacts, err := s.FindBySpec(specName)
	if err != nil {
		return nil, err
	}

	var latest *Artifact
	for _, a := range artifacts {
		if a.Success {
			if latest == nil || a.Timestamp.After(latest.Timestamp) {
				latest = a
			}
		}
	}

	return latest, nil
}

// GetBestByMetric returns the artifact with the best value for a specific metric.
// For duration and step counts, lower is better. For success rate, higher is better.
func (s *Store) GetBestByMetric(specName string, metricName string) (*Artifact, error) {
	artifacts, err := s.FindBySpec(specName)
	if err != nil {
		return nil, err
	}

	var best *Artifact
	var bestValue float64
	isLowerBetter := metricName == "duration_ms" || metricName == "proof_steps" ||
		metricName == "complexity" || metricName == "error_count"

	for _, a := range artifacts {
		if a.Metrics == nil {
			continue
		}

		var val float64
		switch metricName {
		case "duration_ms":
			val = float64(a.Metrics.DurationMs)
		case "proof_steps":
			val = float64(a.Metrics.ProofSteps)
		case "complexity":
			val = float64(a.Metrics.Complexity)
		case "reuse_ratio":
			val = a.Metrics.ReuseRatio
		case "error_count":
			val = float64(a.Metrics.ErrorCount)
		default:
			if v, ok := a.Metrics.Additional[metricName]; ok {
				val = v
			} else {
				continue
			}
		}

		if best == nil {
			best = a
			bestValue = val
			continue
		}

		if isLowerBetter && val < bestValue {
			best = a
			bestValue = val
		} else if !isLowerBetter && val > bestValue {
			best = a
			bestValue = val
		}
	}

	return best, nil
}

// GetMetricHistory returns metric values over time for a spec.
func (s *Store) GetMetricHistory(specName string, metricName string) ([]MetricPoint, error) {
	artifacts, err := s.FindBySpec(specName)
	if err != nil {
		return nil, err
	}

	var points []MetricPoint
	for _, a := range artifacts {
		if a.Metrics == nil {
			continue
		}

		var val float64
		switch metricName {
		case "duration_ms":
			val = float64(a.Metrics.DurationMs)
		case "proof_steps":
			val = float64(a.Metrics.ProofSteps)
		case "complexity":
			val = float64(a.Metrics.Complexity)
		case "reuse_ratio":
			val = a.Metrics.ReuseRatio
		case "error_count":
			val = float64(a.Metrics.ErrorCount)
		default:
			if v, ok := a.Metrics.Additional[metricName]; ok {
				val = v
			} else {
				continue
			}
		}

		points = append(points, MetricPoint{
			Timestamp: a.Timestamp,
			Value:     val,
			Success:   a.Success,
		})
	}

	return points, nil
}

// MetricPoint represents a single metric measurement at a point in time.
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Success   bool      `json:"success"`
}
