// Package pipeline provides the proof validation orchestration.
package pipeline

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/neurosymbolic/validator/internal/ir"
)

// BatchConfig holds configuration for batch validation.
type BatchConfig struct {
	// Workers is the number of parallel workers. Defaults to runtime.NumCPU().
	Workers int

	// Timeout is the per-document timeout. Zero means no timeout.
	Timeout time.Duration

	// StopOnError stops the batch on the first error if true.
	StopOnError bool

	// ProgressCallback is called after each document is processed.
	// completed is the number of documents processed so far.
	// total is the total number of documents.
	ProgressCallback func(completed, total int)
}

// BatchResult holds the aggregated results of a batch validation run.
type BatchResult struct {
	// Results contains the individual document results.
	Results []*DocumentResult

	// TotalDuration is the total time taken for the entire batch.
	TotalDuration time.Duration

	// SuccessCount is the number of successfully validated documents.
	SuccessCount int

	// FailureCount is the number of failed validations.
	FailureCount int

	// Errors contains all errors encountered during the batch.
	Errors []error
}

// DocumentResult holds the validation result for a single document.
type DocumentResult struct {
	// DocumentID is the identifier for this document (if provided via RunWithIDs).
	DocumentID string

	// ValidationResult is the result from the orchestrator.
	ValidationResult *ValidationResult

	// Duration is the time taken to validate this document.
	Duration time.Duration

	// Error is any error that occurred during validation.
	Error error
}

// indexedResult is used internally to track result ordering.
type indexedResult struct {
	*DocumentResult
	index int
}

// BatchRunner runs batch validation of multiple documents in parallel.
type BatchRunner struct {
	orchestrator *Orchestrator
	config       BatchConfig
}

// NewBatchRunner creates a new BatchRunner with the given orchestrator and config.
func NewBatchRunner(orchestrator *Orchestrator, config BatchConfig) *BatchRunner {
	if config.Workers <= 0 {
		config.Workers = runtime.NumCPU()
	}
	return &BatchRunner{
		orchestrator: orchestrator,
		config:       config,
	}
}

// documentJob represents a document to be validated.
type documentJob struct {
	index    int
	id       string
	document *ir.Document
}

// Run validates multiple documents in parallel and returns aggregated results.
func (b *BatchRunner) Run(ctx context.Context, documents []*ir.Document) *BatchResult {
	docMap := make(map[string]*ir.Document, len(documents))
	for i, doc := range documents {
		// Use index as ID when no explicit ID is provided
		docMap[string(rune(i))] = doc
	}

	// Create jobs preserving order
	jobs := make([]documentJob, len(documents))
	for i, doc := range documents {
		jobs[i] = documentJob{
			index:    i,
			id:       "",
			document: doc,
		}
	}

	return b.runJobs(ctx, jobs, len(documents))
}

// RunWithIDs validates multiple documents in parallel, preserving document IDs.
func (b *BatchRunner) RunWithIDs(ctx context.Context, docMap map[string]*ir.Document) *BatchResult {
	jobs := make([]documentJob, 0, len(docMap))
	i := 0
	for id, doc := range docMap {
		jobs = append(jobs, documentJob{
			index:    i,
			id:       id,
			document: doc,
		})
		i++
	}

	return b.runJobs(ctx, jobs, len(docMap))
}

// runJobs executes the validation jobs using a worker pool.
func (b *BatchRunner) runJobs(ctx context.Context, jobs []documentJob, total int) *BatchResult {
	start := time.Now()

	if total == 0 {
		return &BatchResult{
			Results:       []*DocumentResult{},
			TotalDuration: time.Since(start),
		}
	}

	// Create a cancellable context for stop-on-error behavior
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Channels for job distribution and result collection
	jobChan := make(chan documentJob, total)
	resultChan := make(chan *indexedResult, total)

	// Track if we should stop processing
	var stopped atomic.Bool

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < b.config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.worker(ctx, jobChan, resultChan, &stopped)
		}()
	}

	// Send jobs to workers
	go func() {
		for _, job := range jobs {
			if stopped.Load() {
				break
			}
			select {
			case jobChan <- job:
			case <-ctx.Done():
				break
			}
		}
		close(jobChan)
	}()

	// Close result channel when all workers are done
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	results := make([]*DocumentResult, total)
	var completed int32
	var successCount, failureCount int
	var errors []error
	var mu sync.Mutex

	for indexed := range resultChan {
		mu.Lock()
		results[indexed.index] = indexed.DocumentResult
		if indexed.Error != nil || (indexed.ValidationResult != nil && !indexed.ValidationResult.Success) {
			failureCount++
			if indexed.Error != nil {
				errors = append(errors, indexed.Error)
			}
			if b.config.StopOnError && !stopped.Load() {
				stopped.Store(true)
				cancel()
			}
		} else {
			successCount++
		}
		mu.Unlock()

		newCompleted := atomic.AddInt32(&completed, 1)
		if b.config.ProgressCallback != nil {
			b.config.ProgressCallback(int(newCompleted), total)
		}
	}

	// Filter out nil results (from jobs that weren't processed due to stop-on-error)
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
		Errors:        errors,
	}
}

// worker processes jobs from the job channel and sends results to the result channel.
func (b *BatchRunner) worker(ctx context.Context, jobs <-chan documentJob, results chan<- *indexedResult, stopped *atomic.Bool) {
	for job := range jobs {
		if stopped.Load() {
			return
		}

		select {
		case <-ctx.Done():
			return
		default:
		}

		result := b.processDocument(ctx, job)

		select {
		case results <- result:
		case <-ctx.Done():
			return
		}
	}
}

// processDocument validates a single document with timeout handling.
func (b *BatchRunner) processDocument(ctx context.Context, job documentJob) *indexedResult {
	start := time.Now()

	result := &indexedResult{
		DocumentResult: &DocumentResult{
			DocumentID: job.id,
		},
		index: job.index,
	}

	// Apply per-document timeout if configured
	var docCtx context.Context
	var docCancel context.CancelFunc
	if b.config.Timeout > 0 {
		docCtx, docCancel = context.WithTimeout(ctx, b.config.Timeout)
	} else {
		docCtx, docCancel = context.WithCancel(ctx)
	}
	defer docCancel()

	// Run validation
	validationResult, err := b.orchestrator.Validate(docCtx, job.document)
	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err
	} else {
		result.ValidationResult = validationResult
		if validationResult != nil && validationResult.Error != nil {
			result.Error = validationResult.Error
		}
	}

	return result
}
