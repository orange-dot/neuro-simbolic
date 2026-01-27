// Package benchmarks provides a benchmark suite for measuring proof system performance.
package benchmarks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
	"github.com/neurosymbolic/validator/internal/metrics"
	"github.com/neurosymbolic/validator/internal/pipeline"
)

// Difficulty classifies benchmark difficulty.
type Difficulty string

const (
	// DifficultyEasy requires simple proofs (simp, rfl).
	DifficultyEasy Difficulty = "easy"
	// DifficultyMedium requires moderate proof effort (omega, linarith).
	DifficultyMedium Difficulty = "medium"
	// DifficultyHard requires complex proofs or custom tactics.
	DifficultyHard Difficulty = "hard"
)

// Benchmark represents a single benchmark specification.
type Benchmark struct {
	// Name is the unique identifier for this benchmark.
	Name string `json:"name"`

	// Description explains what this benchmark tests.
	Description string `json:"description"`

	// Difficulty classifies the expected proof complexity.
	Difficulty Difficulty `json:"difficulty"`

	// Domain is the mathematical domain (e.g., "nat", "list").
	Domain string `json:"domain"`

	// IR is the IR document for this benchmark.
	IR *ir.Document `json:"ir"`

	// ExpectedSuccess indicates if the proof should succeed.
	ExpectedSuccess bool `json:"expected_success"`

	// Tags for filtering benchmarks.
	Tags []string `json:"tags,omitempty"`
}

// BenchmarkResult contains the result of running a single benchmark.
type BenchmarkResult struct {
	// Name is the benchmark name.
	Name string `json:"name"`

	// Difficulty is the benchmark difficulty.
	Difficulty Difficulty `json:"difficulty"`

	// Success indicates if the proof succeeded.
	Success bool `json:"success"`

	// AsExpected indicates if the result matched expectations.
	AsExpected bool `json:"as_expected"`

	// Duration is how long the benchmark took.
	Duration time.Duration `json:"duration"`

	// Metrics contains detailed metrics.
	Metrics *metrics.MetricReport `json:"metrics,omitempty"`

	// Error contains any error message.
	Error string `json:"error,omitempty"`
}

// SuiteResult contains the result of running a benchmark suite.
type SuiteResult struct {
	// StartTime when the suite started.
	StartTime time.Time `json:"start_time"`

	// EndTime when the suite finished.
	EndTime time.Time `json:"end_time"`

	// Duration is the total time.
	Duration time.Duration `json:"duration"`

	// Results are the individual benchmark results.
	Results []BenchmarkResult `json:"results"`

	// Summary contains aggregate statistics.
	Summary SuiteSummary `json:"summary"`
}

// SuiteSummary contains aggregate statistics.
type SuiteSummary struct {
	// Total benchmarks run.
	Total int `json:"total"`

	// Passed benchmarks.
	Passed int `json:"passed"`

	// Failed benchmarks.
	Failed int `json:"failed"`

	// Unexpected results.
	Unexpected int `json:"unexpected"`

	// ByDifficulty breaks down results by difficulty.
	ByDifficulty map[Difficulty]DifficultyStats `json:"by_difficulty"`

	// AverageDuration across all benchmarks.
	AverageDuration time.Duration `json:"average_duration"`

	// MedianDuration across all benchmarks.
	MedianDuration time.Duration `json:"median_duration"`
}

// DifficultyStats contains statistics for a difficulty level.
type DifficultyStats struct {
	Total   int           `json:"total"`
	Passed  int           `json:"passed"`
	Average time.Duration `json:"average_duration"`
}

// Suite manages a collection of benchmarks.
type Suite struct {
	// Name of the suite.
	Name string

	// Benchmarks in this suite.
	Benchmarks []*Benchmark

	// Orchestrator for running proofs.
	Orchestrator *pipeline.Orchestrator

	// Timeout per benchmark.
	Timeout time.Duration

	// Verbose output.
	Verbose bool
}

// NewSuite creates a new benchmark suite.
func NewSuite(name string, orchestrator *pipeline.Orchestrator) *Suite {
	return &Suite{
		Name:         name,
		Benchmarks:   make([]*Benchmark, 0),
		Orchestrator: orchestrator,
		Timeout:      2 * time.Minute,
	}
}

// Add adds a benchmark to the suite.
func (s *Suite) Add(b *Benchmark) {
	s.Benchmarks = append(s.Benchmarks, b)
}

// LoadFromDir loads benchmarks from a directory of JSON files.
func (s *Suite) LoadFromDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading benchmark directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		b, err := LoadBenchmark(path)
		if err != nil {
			if s.Verbose {
				fmt.Printf("Warning: skipping %s: %v\n", entry.Name(), err)
			}
			continue
		}

		s.Benchmarks = append(s.Benchmarks, b)
	}

	return nil
}

// LoadBenchmark loads a single benchmark from a JSON file.
func LoadBenchmark(path string) (*Benchmark, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var b Benchmark
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}

	if b.Name == "" {
		b.Name = filepath.Base(path)
	}

	return &b, nil
}

// Run executes all benchmarks in the suite.
func (s *Suite) Run(ctx context.Context) (*SuiteResult, error) {
	result := &SuiteResult{
		StartTime: time.Now(),
		Results:   make([]BenchmarkResult, 0, len(s.Benchmarks)),
		Summary: SuiteSummary{
			ByDifficulty: make(map[Difficulty]DifficultyStats),
		},
	}

	for _, b := range s.Benchmarks {
		select {
		case <-ctx.Done():
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			s.computeSummary(result)
			return result, ctx.Err()
		default:
		}

		if s.Verbose {
			fmt.Printf("Running benchmark: %s (%s)...\n", b.Name, b.Difficulty)
		}

		br := s.runBenchmark(ctx, b)
		result.Results = append(result.Results, br)

		if s.Verbose {
			status := "PASS"
			if !br.Success {
				status = "FAIL"
			}
			if !br.AsExpected {
				status += " (UNEXPECTED)"
			}
			fmt.Printf("  %s: %s (%v)\n", b.Name, status, br.Duration)
		}
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	s.computeSummary(result)

	return result, nil
}

// RunFiltered runs benchmarks matching a filter.
func (s *Suite) RunFiltered(ctx context.Context, filter func(*Benchmark) bool) (*SuiteResult, error) {
	filtered := &Suite{
		Name:         s.Name + " (filtered)",
		Orchestrator: s.Orchestrator,
		Timeout:      s.Timeout,
		Verbose:      s.Verbose,
	}

	for _, b := range s.Benchmarks {
		if filter(b) {
			filtered.Benchmarks = append(filtered.Benchmarks, b)
		}
	}

	return filtered.Run(ctx)
}

// RunByDifficulty runs benchmarks of a specific difficulty.
func (s *Suite) RunByDifficulty(ctx context.Context, difficulty Difficulty) (*SuiteResult, error) {
	return s.RunFiltered(ctx, func(b *Benchmark) bool {
		return b.Difficulty == difficulty
	})
}

// runBenchmark runs a single benchmark.
func (s *Suite) runBenchmark(ctx context.Context, b *Benchmark) BenchmarkResult {
	result := BenchmarkResult{
		Name:       b.Name,
		Difficulty: b.Difficulty,
	}

	// Apply timeout
	benchCtx := ctx
	if s.Timeout > 0 {
		var cancel context.CancelFunc
		benchCtx, cancel = context.WithTimeout(ctx, s.Timeout)
		defer cancel()
	}

	start := time.Now()

	// Run validation
	validationResult, err := s.Orchestrator.Validate(benchCtx, b.IR)

	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err.Error()
		result.Success = false
	} else if validationResult != nil {
		result.Success = validationResult.Success
		result.Metrics = validationResult.Metrics
		if validationResult.Error != nil {
			result.Error = validationResult.Error.Error()
		}
	}

	result.AsExpected = result.Success == b.ExpectedSuccess

	return result
}

// computeSummary computes aggregate statistics.
func (s *Suite) computeSummary(result *SuiteResult) {
	if len(result.Results) == 0 {
		return
	}

	var totalDuration time.Duration
	durations := make([]time.Duration, 0, len(result.Results))

	diffStats := make(map[Difficulty]*struct {
		total   int
		passed  int
		duration time.Duration
	})

	for _, r := range result.Results {
		result.Summary.Total++
		totalDuration += r.Duration
		durations = append(durations, r.Duration)

		if r.Success {
			result.Summary.Passed++
		} else {
			result.Summary.Failed++
		}

		if !r.AsExpected {
			result.Summary.Unexpected++
		}

		// Track by difficulty
		if _, ok := diffStats[r.Difficulty]; !ok {
			diffStats[r.Difficulty] = &struct {
				total   int
				passed  int
				duration time.Duration
			}{}
		}
		diffStats[r.Difficulty].total++
		diffStats[r.Difficulty].duration += r.Duration
		if r.Success {
			diffStats[r.Difficulty].passed++
		}
	}

	result.Summary.AverageDuration = totalDuration / time.Duration(len(result.Results))

	// Compute median
	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})
	result.Summary.MedianDuration = durations[len(durations)/2]

	// Convert difficulty stats
	for diff, stats := range diffStats {
		result.Summary.ByDifficulty[diff] = DifficultyStats{
			Total:   stats.total,
			Passed:  stats.passed,
			Average: stats.duration / time.Duration(stats.total),
		}
	}
}

// Compare compares two suite results.
func Compare(baseline, current *SuiteResult) *ComparisonResult {
	result := &ComparisonResult{
		Baseline: baseline.Summary,
		Current:  current.Summary,
		Changes:  make([]BenchmarkChange, 0),
	}

	// Build maps for comparison
	baselineMap := make(map[string]BenchmarkResult)
	for _, r := range baseline.Results {
		baselineMap[r.Name] = r
	}

	for _, c := range current.Results {
		if b, ok := baselineMap[c.Name]; ok {
			if b.Success != c.Success || c.Duration < b.Duration*80/100 || c.Duration > b.Duration*120/100 {
				change := BenchmarkChange{
					Name:             c.Name,
					BaselineSuccess:  b.Success,
					CurrentSuccess:   c.Success,
					BaselineDuration: b.Duration,
					CurrentDuration:  c.Duration,
				}

				if c.Success && !b.Success {
					change.Type = "improvement"
				} else if !c.Success && b.Success {
					change.Type = "regression"
				} else if c.Duration < b.Duration*80/100 {
					change.Type = "faster"
				} else if c.Duration > b.Duration*120/100 {
					change.Type = "slower"
				}

				result.Changes = append(result.Changes, change)
			}
		}
	}

	// Compute overall status
	for _, change := range result.Changes {
		if change.Type == "regression" {
			result.OverallStatus = "regression"
			return result
		}
	}

	improvements := 0
	for _, change := range result.Changes {
		if change.Type == "improvement" || change.Type == "faster" {
			improvements++
		}
	}

	if improvements > 0 {
		result.OverallStatus = "improved"
	} else {
		result.OverallStatus = "stable"
	}

	return result
}

// ComparisonResult contains the result of comparing two suite runs.
type ComparisonResult struct {
	Baseline      SuiteSummary      `json:"baseline"`
	Current       SuiteSummary      `json:"current"`
	Changes       []BenchmarkChange `json:"changes"`
	OverallStatus string            `json:"overall_status"`
}

// BenchmarkChange describes a change in a benchmark result.
type BenchmarkChange struct {
	Name             string        `json:"name"`
	Type             string        `json:"type"` // improvement, regression, faster, slower
	BaselineSuccess  bool          `json:"baseline_success"`
	CurrentSuccess   bool          `json:"current_success"`
	BaselineDuration time.Duration `json:"baseline_duration"`
	CurrentDuration  time.Duration `json:"current_duration"`
}

// SaveResult saves a suite result to a JSON file.
func SaveResult(result *SuiteResult, path string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadResult loads a suite result from a JSON file.
func LoadResult(path string) (*SuiteResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var result SuiteResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
