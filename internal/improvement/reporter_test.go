package improvement

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewProgressReporter(t *testing.T) {
	pr := NewProgressReporter()
	if pr == nil {
		t.Fatal("NewProgressReporter returned nil")
	}
	if pr.callbacks == nil {
		t.Error("callbacks slice should be initialized")
	}
}

func TestProgressReporter_Subscribe(t *testing.T) {
	pr := NewProgressReporter()

	var called bool
	callback := func(event ProgressEvent) {
		called = true
	}

	pr.Subscribe(callback)

	// Emit an event to verify subscription
	pr.Emit(ProgressEvent{Type: "test"})

	if !called {
		t.Error("callback should have been called after subscription")
	}
}

func TestProgressReporter_SubscribeNil(t *testing.T) {
	pr := NewProgressReporter()

	// Should not panic
	pr.Subscribe(nil)

	pr.mu.RLock()
	count := len(pr.callbacks)
	pr.mu.RUnlock()

	if count != 0 {
		t.Error("nil callback should not be added")
	}
}

func TestProgressReporter_Unsubscribe(t *testing.T) {
	pr := NewProgressReporter()

	callCount := 0
	callback := func(event ProgressEvent) {
		callCount++
	}

	pr.Subscribe(callback)
	pr.Emit(ProgressEvent{Type: "test"})

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}

	pr.Unsubscribe(callback)
	pr.Emit(ProgressEvent{Type: "test"})

	if callCount != 1 {
		t.Errorf("expected still 1 call after unsubscribe, got %d", callCount)
	}
}

func TestProgressReporter_UnsubscribeNil(t *testing.T) {
	pr := NewProgressReporter()

	// Should not panic
	pr.Unsubscribe(nil)
}

func TestProgressReporter_UnsubscribeNonexistent(t *testing.T) {
	pr := NewProgressReporter()

	callback1 := func(event ProgressEvent) {}
	callback2 := func(event ProgressEvent) {}

	pr.Subscribe(callback1)
	pr.Unsubscribe(callback2) // Should not remove callback1

	pr.mu.RLock()
	count := len(pr.callbacks)
	pr.mu.RUnlock()

	if count != 1 {
		t.Errorf("expected 1 callback, got %d", count)
	}
}

func TestProgressReporter_Emit(t *testing.T) {
	pr := NewProgressReporter()

	var receivedEvent ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		receivedEvent = event
	})

	testEvent := ProgressEvent{
		Type:      "test_event",
		Iteration: 42,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"key": "value"},
	}

	pr.Emit(testEvent)

	if receivedEvent.Type != testEvent.Type {
		t.Errorf("expected type %q, got %q", testEvent.Type, receivedEvent.Type)
	}
	if receivedEvent.Iteration != testEvent.Iteration {
		t.Errorf("expected iteration %d, got %d", testEvent.Iteration, receivedEvent.Iteration)
	}
	if receivedEvent.Data["key"] != "value" {
		t.Error("event data not passed correctly")
	}
}

func TestProgressReporter_MultipleCallbacks(t *testing.T) {
	pr := NewProgressReporter()

	var count1, count2, count3 int

	pr.Subscribe(func(event ProgressEvent) { count1++ })
	pr.Subscribe(func(event ProgressEvent) { count2++ })
	pr.Subscribe(func(event ProgressEvent) { count3++ })

	pr.Emit(ProgressEvent{Type: "test"})

	if count1 != 1 || count2 != 1 || count3 != 1 {
		t.Errorf("expected all callbacks called once, got %d, %d, %d", count1, count2, count3)
	}

	pr.Emit(ProgressEvent{Type: "test"})

	if count1 != 2 || count2 != 2 || count3 != 2 {
		t.Errorf("expected all callbacks called twice, got %d, %d, %d", count1, count2, count3)
	}
}

func TestProgressReporter_EmitIterationStart(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	pr.EmitIterationStart(5)

	if received.Type != "iteration_start" {
		t.Errorf("expected type 'iteration_start', got %q", received.Type)
	}
	if received.Iteration != 5 {
		t.Errorf("expected iteration 5, got %d", received.Iteration)
	}
	if received.Timestamp.IsZero() {
		t.Error("timestamp should be set")
	}
	if received.Data == nil {
		t.Error("data should not be nil")
	}
}

func TestProgressReporter_EmitIterationEnd(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	pr.EmitIterationEnd(10, true, 500*time.Millisecond)

	if received.Type != "iteration_end" {
		t.Errorf("expected type 'iteration_end', got %q", received.Type)
	}
	if received.Iteration != 10 {
		t.Errorf("expected iteration 10, got %d", received.Iteration)
	}
	if improved, ok := received.Data["improved"].(bool); !ok || !improved {
		t.Error("expected improved=true in data")
	}
	if duration, ok := received.Data["duration"].(time.Duration); !ok || duration != 500*time.Millisecond {
		t.Errorf("expected duration=500ms, got %v", received.Data["duration"])
	}
}

func TestProgressReporter_EmitCandidateEvaluated(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	pr.EmitCandidateEvaluated(3, true, 0.85)

	if received.Type != "candidate_evaluated" {
		t.Errorf("expected type 'candidate_evaluated', got %q", received.Type)
	}
	if received.Iteration != 3 {
		t.Errorf("expected iteration 3, got %d", received.Iteration)
	}
	if success, ok := received.Data["success"].(bool); !ok || !success {
		t.Error("expected success=true in data")
	}
	if utility, ok := received.Data["utility"].(float64); !ok || utility != 0.85 {
		t.Errorf("expected utility=0.85, got %v", received.Data["utility"])
	}
}

func TestProgressReporter_EmitImprovementFound(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	pr.EmitImprovementFound(7, 0.92)

	if received.Type != "improvement_found" {
		t.Errorf("expected type 'improvement_found', got %q", received.Type)
	}
	if received.Iteration != 7 {
		t.Errorf("expected iteration 7, got %d", received.Iteration)
	}
	if utility, ok := received.Data["utility"].(float64); !ok || utility != 0.92 {
		t.Errorf("expected utility=0.92, got %v", received.Data["utility"])
	}
}

func TestProgressReporter_EmitConvergenceCheck(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	status := &ConvergenceStatus{
		Converged:                  true,
		Reason:                     "no_improvement",
		ConvergenceScore:           1.0,
		IterationsSinceImprovement: 15,
		FrontierStableFor:          5,
		OscillationDetected:        false,
		AverageImprovement:         0.001,
	}

	pr.EmitConvergenceCheck(status)

	if received.Type != "convergence_check" {
		t.Errorf("expected type 'convergence_check', got %q", received.Type)
	}
	if converged, ok := received.Data["converged"].(bool); !ok || !converged {
		t.Error("expected converged=true in data")
	}
	if reason, ok := received.Data["reason"].(string); !ok || reason != "no_improvement" {
		t.Errorf("expected reason='no_improvement', got %v", received.Data["reason"])
	}
	if score, ok := received.Data["convergence_score"].(float64); !ok || score != 1.0 {
		t.Errorf("expected convergence_score=1.0, got %v", received.Data["convergence_score"])
	}
}

func TestProgressReporter_EmitConvergenceCheckNil(t *testing.T) {
	pr := NewProgressReporter()

	var received ProgressEvent
	pr.Subscribe(func(event ProgressEvent) {
		received = event
	})

	// Should not panic with nil status
	pr.EmitConvergenceCheck(nil)

	if received.Type != "convergence_check" {
		t.Errorf("expected type 'convergence_check', got %q", received.Type)
	}
	if received.Data == nil {
		t.Error("data should be initialized even with nil status")
	}
}

func TestProgressReporter_ConcurrentAccess(t *testing.T) {
	pr := NewProgressReporter()

	var eventCount int64
	pr.Subscribe(func(event ProgressEvent) {
		atomic.AddInt64(&eventCount, 1)
	})

	var wg sync.WaitGroup
	numGoroutines := 10
	numEmitsPerGoroutine := 100

	// Concurrent emits
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numEmitsPerGoroutine; j++ {
				pr.Emit(ProgressEvent{
					Type:      "concurrent_test",
					Iteration: id*numEmitsPerGoroutine + j,
				})
			}
		}(i)
	}

	wg.Wait()

	expected := int64(numGoroutines * numEmitsPerGoroutine)
	if eventCount != expected {
		t.Errorf("expected %d events, got %d", expected, eventCount)
	}
}

func TestProgressReporter_ConcurrentSubscribeEmit(t *testing.T) {
	pr := NewProgressReporter()

	var wg sync.WaitGroup
	done := make(chan struct{})

	// Subscriber goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			pr.Subscribe(func(event ProgressEvent) {})
		}
	}()

	// Emitter goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			pr.Emit(ProgressEvent{Type: "test", Iteration: i})
		}
	}()

	// Unsubscriber goroutine (will try to unsubscribe non-existent)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			pr.Unsubscribe(func(event ProgressEvent) {})
		}
	}()

	// Wait with timeout
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent access test timed out, possible deadlock")
	}
}

func TestProgressEvent_Fields(t *testing.T) {
	now := time.Now()
	event := ProgressEvent{
		Type:      "test_type",
		Iteration: 42,
		Timestamp: now,
		Data: map[string]interface{}{
			"key1": "value1",
			"key2": 123,
		},
	}

	if event.Type != "test_type" {
		t.Errorf("expected Type 'test_type', got %q", event.Type)
	}
	if event.Iteration != 42 {
		t.Errorf("expected Iteration 42, got %d", event.Iteration)
	}
	if !event.Timestamp.Equal(now) {
		t.Errorf("expected Timestamp %v, got %v", now, event.Timestamp)
	}
	if event.Data["key1"] != "value1" {
		t.Error("Data key1 mismatch")
	}
	if event.Data["key2"] != 123 {
		t.Error("Data key2 mismatch")
	}
}
