// Package improvement provides the self-improvement loop with safety guarantees.
package improvement

import (
	"reflect"
	"sync"
	"time"
)

// ProgressEvent represents an event emitted during the improvement loop.
type ProgressEvent struct {
	// Type identifies the event kind.
	// Valid values: "iteration_start", "iteration_end", "candidate_evaluated",
	// "improvement_found", "convergence_check"
	Type string

	// Iteration is the current iteration number.
	Iteration int

	// Timestamp when the event occurred.
	Timestamp time.Time

	// Data contains event-specific information.
	Data map[string]interface{}
}

// ProgressCallback is a function that receives progress events.
type ProgressCallback func(event ProgressEvent)

// ProgressReporter manages progress event distribution to subscribers.
type ProgressReporter struct {
	mu        sync.RWMutex
	callbacks []ProgressCallback
}

// NewProgressReporter creates a new progress reporter.
func NewProgressReporter() *ProgressReporter {
	return &ProgressReporter{
		callbacks: make([]ProgressCallback, 0),
	}
}

// Subscribe adds a callback to receive progress events.
func (pr *ProgressReporter) Subscribe(callback ProgressCallback) {
	if callback == nil {
		return
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	pr.callbacks = append(pr.callbacks, callback)
}

// Unsubscribe removes a callback from receiving progress events.
// Note: This compares function pointers, which only works reliably for
// the same function value (not different closures with the same code).
func (pr *ProgressReporter) Unsubscribe(callback ProgressCallback) {
	if callback == nil {
		return
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()

	// Find and remove the callback by comparing function pointers
	targetPtr := reflect.ValueOf(callback).Pointer()
	for i, cb := range pr.callbacks {
		if reflect.ValueOf(cb).Pointer() == targetPtr {
			pr.callbacks = append(pr.callbacks[:i], pr.callbacks[i+1:]...)
			return
		}
	}
}

// Emit sends an event to all subscribed callbacks.
func (pr *ProgressReporter) Emit(event ProgressEvent) {
	pr.mu.RLock()
	callbacks := make([]ProgressCallback, len(pr.callbacks))
	copy(callbacks, pr.callbacks)
	pr.mu.RUnlock()

	for _, cb := range callbacks {
		cb(event)
	}
}

// EmitIterationStart emits an iteration_start event.
func (pr *ProgressReporter) EmitIterationStart(iteration int) {
	pr.Emit(ProgressEvent{
		Type:      "iteration_start",
		Iteration: iteration,
		Timestamp: time.Now(),
		Data:      make(map[string]interface{}),
	})
}

// EmitIterationEnd emits an iteration_end event.
func (pr *ProgressReporter) EmitIterationEnd(iteration int, improved bool, duration time.Duration) {
	pr.Emit(ProgressEvent{
		Type:      "iteration_end",
		Iteration: iteration,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"improved": improved,
			"duration": duration,
		},
	})
}

// EmitCandidateEvaluated emits a candidate_evaluated event.
func (pr *ProgressReporter) EmitCandidateEvaluated(iteration int, success bool, utility float64) {
	pr.Emit(ProgressEvent{
		Type:      "candidate_evaluated",
		Iteration: iteration,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
			"utility": utility,
		},
	})
}

// EmitImprovementFound emits an improvement_found event.
func (pr *ProgressReporter) EmitImprovementFound(iteration int, utility float64) {
	pr.Emit(ProgressEvent{
		Type:      "improvement_found",
		Iteration: iteration,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"utility": utility,
		},
	})
}

// EmitConvergenceCheck emits a convergence_check event.
func (pr *ProgressReporter) EmitConvergenceCheck(status *ConvergenceStatus) {
	data := make(map[string]interface{})
	if status != nil {
		data["converged"] = status.Converged
		data["reason"] = status.Reason
		data["convergence_score"] = status.ConvergenceScore
		data["iterations_since_improvement"] = status.IterationsSinceImprovement
		data["frontier_stable_for"] = status.FrontierStableFor
		data["oscillation_detected"] = status.OscillationDetected
		data["average_improvement"] = status.AverageImprovement
	}

	pr.Emit(ProgressEvent{
		Type:      "convergence_check",
		Iteration: 0, // Convergence check is not tied to a specific iteration
		Timestamp: time.Now(),
		Data:      data,
	})
}
