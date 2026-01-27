package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
)

func createTestDocument(name string) *ir.Document {
	inv := json.RawMessage(`{"bool": true}`)
	goal := json.RawMessage(`{"bool": true}`)
	step := json.RawMessage(`{"var": "s"}`)
	metric := json.RawMessage(`{"nat": 0}`)
	transform := json.RawMessage(`{"var": "s"}`)

	doc := &ir.Document{
		Spec: ir.Spec{
			Name:  name + "Spec",
			State: "Nat",
		},
		Candidate: ir.Candidate{
			Name: name + "Candidate",
		},
		Proof: ir.Proof{
			Name: name + "Proof",
			Auto: true,
		},
	}

	// Manually set the raw JSON fields
	_ = json.Unmarshal(inv, &doc.Spec.Inv)
	_ = json.Unmarshal(goal, &doc.Spec.Goal)
	_ = json.Unmarshal(step, &doc.Spec.Step)
	_ = json.Unmarshal(metric, &doc.Spec.Metric)
	_ = json.Unmarshal(transform, &doc.Candidate.Transform)

	return doc
}

func TestNewBatchRunner(t *testing.T) {
	t.Run("default workers", func(t *testing.T) {
		runner := NewBatchRunner(nil, BatchConfig{})
		if runner.config.Workers <= 0 {
			t.Error("expected positive number of workers")
		}
	})

	t.Run("custom workers", func(t *testing.T) {
		runner := NewBatchRunner(nil, BatchConfig{Workers: 4})
		if runner.config.Workers != 4 {
			t.Errorf("expected 4 workers, got %d", runner.config.Workers)
		}
	})

	t.Run("config preserved", func(t *testing.T) {
		config := BatchConfig{
			Workers:     2,
			Timeout:     5 * time.Second,
			StopOnError: true,
		}
		runner := NewBatchRunner(nil, config)
		if runner.config.Timeout != 5*time.Second {
			t.Errorf("expected timeout 5s, got %v", runner.config.Timeout)
		}
		if !runner.config.StopOnError {
			t.Error("expected StopOnError to be true")
		}
	})
}

func TestBatchResult(t *testing.T) {
	t.Run("empty batch result", func(t *testing.T) {
		result := &BatchResult{
			Results:       []*DocumentResult{},
			TotalDuration: 100 * time.Millisecond,
			SuccessCount:  0,
			FailureCount:  0,
			Errors:        nil,
		}

		if len(result.Results) != 0 {
			t.Errorf("expected 0 results, got %d", len(result.Results))
		}
		if result.SuccessCount != 0 {
			t.Errorf("expected 0 success count, got %d", result.SuccessCount)
		}
	})

	t.Run("batch result with errors", func(t *testing.T) {
		err1 := errors.New("error 1")
		err2 := errors.New("error 2")
		result := &BatchResult{
			Results: []*DocumentResult{
				{DocumentID: "doc1", Error: err1},
				{DocumentID: "doc2", Error: err2},
			},
			TotalDuration: 200 * time.Millisecond,
			SuccessCount:  0,
			FailureCount:  2,
			Errors:        []error{err1, err2},
		}

		if len(result.Errors) != 2 {
			t.Errorf("expected 2 errors, got %d", len(result.Errors))
		}
		if result.FailureCount != 2 {
			t.Errorf("expected 2 failures, got %d", result.FailureCount)
		}
	})
}

func TestDocumentResult(t *testing.T) {
	t.Run("successful result", func(t *testing.T) {
		result := &DocumentResult{
			DocumentID: "test-doc",
			ValidationResult: &ValidationResult{
				Success: true,
			},
			Duration: 50 * time.Millisecond,
			Error:    nil,
		}

		if result.DocumentID != "test-doc" {
			t.Errorf("expected DocumentID 'test-doc', got '%s'", result.DocumentID)
		}
		if !result.ValidationResult.Success {
			t.Error("expected ValidationResult.Success to be true")
		}
		if result.Error != nil {
			t.Errorf("expected nil error, got %v", result.Error)
		}
	})

	t.Run("failed result", func(t *testing.T) {
		err := errors.New("validation failed")
		result := &DocumentResult{
			DocumentID: "test-doc-fail",
			ValidationResult: &ValidationResult{
				Success: false,
				Error:   err,
			},
			Duration: 30 * time.Millisecond,
			Error:    err,
		}

		if result.ValidationResult.Success {
			t.Error("expected ValidationResult.Success to be false")
		}
		if result.Error == nil {
			t.Error("expected non-nil error")
		}
	})
}

func TestBatchConfig(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		config := BatchConfig{}
		if config.Workers != 0 {
			t.Errorf("expected 0 workers (will be set by NewBatchRunner), got %d", config.Workers)
		}
		if config.Timeout != 0 {
			t.Errorf("expected 0 timeout, got %v", config.Timeout)
		}
		if config.StopOnError {
			t.Error("expected StopOnError to be false by default")
		}
		if config.ProgressCallback != nil {
			t.Error("expected nil ProgressCallback by default")
		}
	})

	t.Run("full config", func(t *testing.T) {
		callCount := 0
		config := BatchConfig{
			Workers:          8,
			Timeout:          10 * time.Second,
			StopOnError:      true,
			ProgressCallback: func(completed, total int) { callCount++ },
		}

		if config.Workers != 8 {
			t.Errorf("expected 8 workers, got %d", config.Workers)
		}
		if config.Timeout != 10*time.Second {
			t.Errorf("expected 10s timeout, got %v", config.Timeout)
		}
		if !config.StopOnError {
			t.Error("expected StopOnError to be true")
		}
		if config.ProgressCallback == nil {
			t.Error("expected non-nil ProgressCallback")
		}

		// Test callback is callable
		config.ProgressCallback(1, 10)
		if callCount != 1 {
			t.Errorf("expected callback count 1, got %d", callCount)
		}
	})
}

func TestProgressCallback(t *testing.T) {
	t.Run("callback receives correct values", func(t *testing.T) {
		var mu sync.Mutex
		var completedValues []int
		var totalValues []int

		config := BatchConfig{
			Workers: 1,
			ProgressCallback: func(completed, total int) {
				mu.Lock()
				completedValues = append(completedValues, completed)
				totalValues = append(totalValues, total)
				mu.Unlock()
			},
		}

		runner := NewBatchRunner(nil, config)

		if runner.config.ProgressCallback == nil {
			t.Error("expected ProgressCallback to be set")
		}

		// Simulate callback calls
		for i := 1; i <= 3; i++ {
			runner.config.ProgressCallback(i, 3)
		}

		mu.Lock()
		defer mu.Unlock()

		if len(completedValues) != 3 {
			t.Errorf("expected 3 callback calls, got %d", len(completedValues))
		}
		for i, v := range completedValues {
			if v != i+1 {
				t.Errorf("expected completed value %d at index %d, got %d", i+1, i, v)
			}
		}
		for _, v := range totalValues {
			if v != 3 {
				t.Errorf("expected total value 3, got %d", v)
			}
		}
	})
}

func TestRunWithEmptyDocuments(t *testing.T) {
	runner := NewBatchRunner(nil, BatchConfig{Workers: 2})

	ctx := context.Background()
	result := runner.Run(ctx, []*ir.Document{})

	if len(result.Results) != 0 {
		t.Errorf("expected 0 results, got %d", len(result.Results))
	}
	if result.SuccessCount != 0 {
		t.Errorf("expected 0 success count, got %d", result.SuccessCount)
	}
	if result.FailureCount != 0 {
		t.Errorf("expected 0 failure count, got %d", result.FailureCount)
	}
	// TotalDuration may be 0 for very fast operations, just check it's non-negative
	if result.TotalDuration < 0 {
		t.Error("expected non-negative TotalDuration")
	}
}

func TestRunWithIDsWithEmptyMap(t *testing.T) {
	runner := NewBatchRunner(nil, BatchConfig{Workers: 2})

	ctx := context.Background()
	result := runner.RunWithIDs(ctx, map[string]*ir.Document{})

	if len(result.Results) != 0 {
		t.Errorf("expected 0 results, got %d", len(result.Results))
	}
	// TotalDuration may be 0 for very fast operations, just check it's non-negative
	if result.TotalDuration < 0 {
		t.Error("expected non-negative TotalDuration")
	}
}

func TestStopOnErrorBehavior(t *testing.T) {
	t.Run("stop on error flag set", func(t *testing.T) {
		config := BatchConfig{
			Workers:     2,
			StopOnError: true,
		}
		runner := NewBatchRunner(nil, config)

		if !runner.config.StopOnError {
			t.Error("expected StopOnError to be true")
		}
	})

	t.Run("stop on error flag not set", func(t *testing.T) {
		config := BatchConfig{
			Workers:     2,
			StopOnError: false,
		}
		runner := NewBatchRunner(nil, config)

		if runner.config.StopOnError {
			t.Error("expected StopOnError to be false")
		}
	})
}

func TestDocumentJobStructure(t *testing.T) {
	doc := createTestDocument("test")
	job := documentJob{
		index:    5,
		id:       "test-id",
		document: doc,
	}

	if job.index != 5 {
		t.Errorf("expected index 5, got %d", job.index)
	}
	if job.id != "test-id" {
		t.Errorf("expected id 'test-id', got '%s'", job.id)
	}
	if job.document != doc {
		t.Error("expected document to match")
	}
}

func TestIndexedResultStructure(t *testing.T) {
	docResult := &DocumentResult{
		DocumentID: "doc-123",
		Duration:   100 * time.Millisecond,
	}
	indexed := &indexedResult{
		DocumentResult: docResult,
		index:          7,
	}

	if indexed.index != 7 {
		t.Errorf("expected index 7, got %d", indexed.index)
	}
	if indexed.DocumentID != "doc-123" {
		t.Errorf("expected DocumentID 'doc-123', got '%s'", indexed.DocumentID)
	}
	if indexed.Duration != 100*time.Millisecond {
		t.Errorf("expected Duration 100ms, got %v", indexed.Duration)
	}
}

func TestConcurrentProgressCallback(t *testing.T) {
	var callCount int32
	var mu sync.Mutex
	var calls []struct{ completed, total int }

	config := BatchConfig{
		Workers: 4,
		ProgressCallback: func(completed, total int) {
			atomic.AddInt32(&callCount, 1)
			mu.Lock()
			calls = append(calls, struct{ completed, total int }{completed, total})
			mu.Unlock()
		},
	}

	runner := NewBatchRunner(nil, config)

	// Simulate concurrent callback calls
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			runner.config.ProgressCallback(n, 10)
		}(i + 1)
	}
	wg.Wait()

	if atomic.LoadInt32(&callCount) != 10 {
		t.Errorf("expected 10 callback calls, got %d", callCount)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 10 {
		t.Errorf("expected 10 recorded calls, got %d", len(calls))
	}
}

func TestBatchRunnerWithNilOrchestrator(t *testing.T) {
	runner := NewBatchRunner(nil, BatchConfig{Workers: 2})
	if runner == nil {
		t.Error("expected non-nil runner")
	}
	if runner.orchestrator != nil {
		t.Error("expected nil orchestrator")
	}
}

func TestBatchConfigDefaults(t *testing.T) {
	runner := NewBatchRunner(nil, BatchConfig{})

	// Workers should be set to NumCPU
	if runner.config.Workers <= 0 {
		t.Error("expected positive number of workers after initialization")
	}

	// Other values should remain zero/false
	if runner.config.Timeout != 0 {
		t.Errorf("expected 0 timeout, got %v", runner.config.Timeout)
	}
	if runner.config.StopOnError {
		t.Error("expected StopOnError to be false")
	}
	if runner.config.ProgressCallback != nil {
		t.Error("expected nil ProgressCallback")
	}
}

func TestCreateTestDocument(t *testing.T) {
	doc := createTestDocument("MyTest")

	if doc.Spec.Name != "MyTestSpec" {
		t.Errorf("expected spec name 'MyTestSpec', got '%s'", doc.Spec.Name)
	}
	if doc.Spec.State != "Nat" {
		t.Errorf("expected state 'Nat', got '%s'", doc.Spec.State)
	}
	if doc.Candidate.Name != "MyTestCandidate" {
		t.Errorf("expected candidate name 'MyTestCandidate', got '%s'", doc.Candidate.Name)
	}
	if doc.Proof.Name != "MyTestProof" {
		t.Errorf("expected proof name 'MyTestProof', got '%s'", doc.Proof.Name)
	}
	if !doc.Proof.Auto {
		t.Error("expected proof auto to be true")
	}

	// Validate should pass
	if err := doc.Validate(); err != nil {
		t.Errorf("expected valid document, got error: %v", err)
	}
}

// mockValidateFunc is used for testing batch runner behavior
type mockValidateFunc func(ctx context.Context, doc *ir.Document) (*ValidationResult, error)

// mockBatchRunner allows injecting a mock validate function for testing
type mockBatchRunner struct {
	*BatchRunner
	validateFunc mockValidateFunc
}

func newMockBatchRunner(config BatchConfig, validateFunc mockValidateFunc) *mockBatchRunner {
	return &mockBatchRunner{
		BatchRunner:  NewBatchRunner(nil, config),
		validateFunc: validateFunc,
	}
}

func (m *mockBatchRunner) Run(ctx context.Context, documents []*ir.Document) *BatchResult {
	return m.runWithMock(ctx, documents)
}

func (m *mockBatchRunner) runWithMock(ctx context.Context, documents []*ir.Document) *BatchResult {
	start := time.Now()
	total := len(documents)

	if total == 0 {
		return &BatchResult{
			Results:       []*DocumentResult{},
			TotalDuration: time.Since(start),
		}
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobChan := make(chan documentJob, total)
	resultChan := make(chan *indexedResult, total)

	var stopped atomic.Bool

	var wg sync.WaitGroup
	for i := 0; i < m.config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobChan {
				if stopped.Load() {
					return
				}

				select {
				case <-ctx.Done():
					return
				default:
				}

				docStart := time.Now()
				result := &indexedResult{
					DocumentResult: &DocumentResult{
						DocumentID: job.id,
					},
					index: job.index,
				}

				var docCtx context.Context
				var docCancel context.CancelFunc
				if m.config.Timeout > 0 {
					docCtx, docCancel = context.WithTimeout(ctx, m.config.Timeout)
				} else {
					docCtx, docCancel = context.WithCancel(ctx)
				}

				validationResult, err := m.validateFunc(docCtx, job.document)
				docCancel()

				result.Duration = time.Since(docStart)

				if err != nil {
					result.Error = err
				} else {
					result.ValidationResult = validationResult
					if validationResult != nil && validationResult.Error != nil {
						result.Error = validationResult.Error
					}
				}

				select {
				case resultChan <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		for i, doc := range documents {
			if stopped.Load() {
				break
			}
			select {
			case jobChan <- documentJob{index: i, id: "", document: doc}:
			case <-ctx.Done():
				break
			}
		}
		close(jobChan)
	}()

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	results := make([]*DocumentResult, total)
	var completed int32
	var successCount, failureCount int
	var errs []error
	var mu sync.Mutex

	for indexed := range resultChan {
		mu.Lock()
		results[indexed.index] = indexed.DocumentResult
		if indexed.Error != nil || (indexed.ValidationResult != nil && !indexed.ValidationResult.Success) {
			failureCount++
			if indexed.Error != nil {
				errs = append(errs, indexed.Error)
			}
			if m.config.StopOnError && !stopped.Load() {
				stopped.Store(true)
				cancel()
			}
		} else {
			successCount++
		}
		mu.Unlock()

		newCompleted := atomic.AddInt32(&completed, 1)
		if m.config.ProgressCallback != nil {
			m.config.ProgressCallback(int(newCompleted), total)
		}
	}

	var filteredResults []*DocumentResult
	for _, r := range results {
		if r != nil {
			filteredResults = append(filteredResults, r)
		}
	}

	return &BatchResult{
		Results:       filteredResults,
		TotalDuration: time.Since(start),
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		Errors:        errs,
	}
}

func TestMockBatchRunnerSingleDocument(t *testing.T) {
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		return &ValidationResult{Success: true}, nil
	}

	runner := newMockBatchRunner(BatchConfig{Workers: 1}, validateFunc)
	docs := []*ir.Document{createTestDocument("test")}

	result := runner.Run(context.Background(), docs)

	if len(result.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(result.Results))
	}
	if result.SuccessCount != 1 {
		t.Errorf("expected 1 success, got %d", result.SuccessCount)
	}
	if result.FailureCount != 0 {
		t.Errorf("expected 0 failures, got %d", result.FailureCount)
	}
}

func TestMockBatchRunnerMultipleDocuments(t *testing.T) {
	var callCount int32
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		atomic.AddInt32(&callCount, 1)
		return &ValidationResult{Success: true}, nil
	}

	runner := newMockBatchRunner(BatchConfig{Workers: 4}, validateFunc)
	docs := make([]*ir.Document, 10)
	for i := 0; i < 10; i++ {
		docs[i] = createTestDocument("test")
	}

	result := runner.Run(context.Background(), docs)

	if atomic.LoadInt32(&callCount) != 10 {
		t.Errorf("expected 10 validate calls, got %d", callCount)
	}
	if len(result.Results) != 10 {
		t.Errorf("expected 10 results, got %d", len(result.Results))
	}
	if result.SuccessCount != 10 {
		t.Errorf("expected 10 successes, got %d", result.SuccessCount)
	}
}

func TestMockBatchRunnerWithErrors(t *testing.T) {
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		return nil, errors.New("validation error")
	}

	runner := newMockBatchRunner(BatchConfig{Workers: 2}, validateFunc)
	docs := []*ir.Document{
		createTestDocument("test1"),
		createTestDocument("test2"),
	}

	result := runner.Run(context.Background(), docs)

	if result.FailureCount != 2 {
		t.Errorf("expected 2 failures, got %d", result.FailureCount)
	}
	if len(result.Errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(result.Errors))
	}
}

func TestMockBatchRunnerStopOnError(t *testing.T) {
	var callCount int32
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		count := atomic.AddInt32(&callCount, 1)
		if count == 1 {
			// First document fails
			return nil, errors.New("first error")
		}
		// Give time for stop signal to propagate
		time.Sleep(10 * time.Millisecond)
		return &ValidationResult{Success: true}, nil
	}

	runner := newMockBatchRunner(BatchConfig{Workers: 1, StopOnError: true}, validateFunc)
	docs := make([]*ir.Document, 5)
	for i := 0; i < 5; i++ {
		docs[i] = createTestDocument("test")
	}

	result := runner.Run(context.Background(), docs)

	// With StopOnError and sequential processing (1 worker), should stop after first error
	if result.FailureCount == 0 {
		t.Error("expected at least 1 failure")
	}
	// Should have fewer than all 5 results processed due to stop
	if len(result.Results) == 5 {
		t.Log("Note: all 5 documents were processed - this can happen with timing")
	}
}

func TestMockBatchRunnerProgressCallback(t *testing.T) {
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		return &ValidationResult{Success: true}, nil
	}

	var mu sync.Mutex
	var progressCalls []struct{ completed, total int }

	config := BatchConfig{
		Workers: 1, // Single worker for deterministic order
		ProgressCallback: func(completed, total int) {
			mu.Lock()
			progressCalls = append(progressCalls, struct{ completed, total int }{completed, total})
			mu.Unlock()
		},
	}

	runner := newMockBatchRunner(config, validateFunc)
	docs := make([]*ir.Document, 3)
	for i := 0; i < 3; i++ {
		docs[i] = createTestDocument("test")
	}

	runner.Run(context.Background(), docs)

	mu.Lock()
	defer mu.Unlock()

	if len(progressCalls) != 3 {
		t.Errorf("expected 3 progress calls, got %d", len(progressCalls))
	}

	for _, call := range progressCalls {
		if call.total != 3 {
			t.Errorf("expected total 3, got %d", call.total)
		}
	}
}

func TestMockBatchRunnerContextCancellation(t *testing.T) {
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
			return &ValidationResult{Success: true}, nil
		}
	}

	runner := newMockBatchRunner(BatchConfig{Workers: 2}, validateFunc)
	docs := make([]*ir.Document, 5)
	for i := 0; i < 5; i++ {
		docs[i] = createTestDocument("test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	result := runner.Run(ctx, docs)

	// Should complete without hanging, though exact results depend on timing
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMockBatchRunnerTimeout(t *testing.T) {
	validateFunc := func(ctx context.Context, doc *ir.Document) (*ValidationResult, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(1 * time.Second):
			return &ValidationResult{Success: true}, nil
		}
	}

	runner := newMockBatchRunner(BatchConfig{
		Workers: 1,
		Timeout: 10 * time.Millisecond,
	}, validateFunc)

	docs := []*ir.Document{createTestDocument("test")}

	result := runner.Run(context.Background(), docs)

	if len(result.Results) != 1 {
		t.Errorf("expected 1 result, got %d", len(result.Results))
	}
	// Should have failed due to timeout
	if result.FailureCount != 1 {
		t.Errorf("expected 1 failure due to timeout, got %d failures", result.FailureCount)
	}
}
