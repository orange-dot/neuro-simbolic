// Package metrics provides quantitative evaluation of proof improvements.
package metrics

import (
	"encoding/json"
	"time"
)

// MetricReport captures quantitative measurements for a proof attempt.
type MetricReport struct {
	// ProofSuccess indicates if the proof completed successfully.
	ProofSuccess bool `json:"proof_success"`

	// DurationMs is the proof checking duration in milliseconds.
	DurationMs int64 `json:"duration_ms"`

	// ProofSteps is the number of proof steps (heartbeat count from Lean).
	// -1 if not available.
	ProofSteps int `json:"proof_steps"`

	// Complexity is a measure of the IR/proof complexity.
	// Higher values indicate more complex specifications.
	Complexity int `json:"complexity"`

	// ReuseRatio is the fraction of proof steps reused from cache [0.0, 1.0].
	ReuseRatio float64 `json:"reuse_ratio"`

	// ErrorCount is the number of errors in the proof attempt.
	ErrorCount int `json:"error_count"`

	// WarningCount is the number of warnings in the proof attempt.
	WarningCount int `json:"warning_count"`

	// Timestamp when the metrics were collected.
	Timestamp time.Time `json:"timestamp"`

	// IRHash is the SHA256 hash of the IR document (for caching).
	IRHash string `json:"ir_hash"`

	// AdditionalMetrics holds domain-specific metrics.
	AdditionalMetrics map[string]float64 `json:"additional_metrics,omitempty"`
}

// NewMetricReport creates a new MetricReport with defaults.
func NewMetricReport() *MetricReport {
	return &MetricReport{
		ProofSteps:        -1,
		Timestamp:         time.Now(),
		AdditionalMetrics: make(map[string]float64),
	}
}

// SetDuration sets the duration from a time.Duration.
func (m *MetricReport) SetDuration(d time.Duration) {
	m.DurationMs = d.Milliseconds()
}

// Duration returns the duration as a time.Duration.
func (m *MetricReport) Duration() time.Duration {
	return time.Duration(m.DurationMs) * time.Millisecond
}

// JSON returns the JSON representation of the report.
func (m *MetricReport) JSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

// MetricWeight defines the weight for a metric in multi-objective optimization.
type MetricWeight struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
	// Higher indicates if higher values are better (true) or worse (false).
	Higher bool `json:"higher"`
}

// DefaultWeights returns the default metric weights for evaluation.
func DefaultWeights() []MetricWeight {
	return []MetricWeight{
		{Name: "proof_success", Weight: 1.0, Higher: true},
		{Name: "duration_ms", Weight: 0.3, Higher: false},
		{Name: "proof_steps", Weight: 0.2, Higher: false},
		{Name: "complexity", Weight: 0.1, Higher: false},
		{Name: "reuse_ratio", Weight: 0.2, Higher: true},
		{Name: "error_count", Weight: 0.5, Higher: false},
	}
}

// ComparisonResult indicates the result of comparing two MetricReports.
type ComparisonResult int

const (
	// BetterThan indicates the first report is strictly better.
	BetterThan ComparisonResult = 1
	// WorseThan indicates the first report is strictly worse.
	WorseThan ComparisonResult = -1
	// Incomparable indicates neither dominates the other (Pareto-incomparable).
	Incomparable ComparisonResult = 0
	// Equal indicates the reports are equal on all metrics.
	Equal ComparisonResult = 2
)

func (c ComparisonResult) String() string {
	switch c {
	case BetterThan:
		return "better"
	case WorseThan:
		return "worse"
	case Incomparable:
		return "incomparable"
	case Equal:
		return "equal"
	default:
		return "unknown"
	}
}

// AcceptDecision represents whether a candidate should be accepted.
type AcceptDecision struct {
	Accept  bool             `json:"accept"`
	Reason  string           `json:"reason"`
	Compare ComparisonResult `json:"comparison"`
	// Scores for each metric (normalized 0-1, higher is better).
	NormalizedScores map[string]float64 `json:"normalized_scores,omitempty"`
}
