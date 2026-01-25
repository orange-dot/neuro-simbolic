// Package lean provides Lean 4 subprocess management.
package lean

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Runner executes Lean 4 commands via subprocess.
type Runner struct {
	// WorkDir is the Lean project directory containing lakefile.lean.
	WorkDir string

	// Timeout is the maximum duration for a single proof attempt.
	Timeout time.Duration
}

// NewRunner creates a new Lean runner.
func NewRunner(workDir string) *Runner {
	return &Runner{
		WorkDir: workDir,
		Timeout: 60 * time.Second,
	}
}

// Result represents the outcome of a Lean build.
type Result struct {
	Success     bool
	ExitCode    int
	Stdout      string
	Stderr      string
	Duration    time.Duration
	TimedOut    bool
	Diagnostics []Diagnostic
}

// Diagnostic represents a Lean compiler diagnostic message.
type Diagnostic struct {
	File     string
	Line     int
	Column   int
	Severity string // "error", "warning", "info"
	Message  string
}

// Build runs `lake build` in the work directory.
func (r *Runner) Build(ctx context.Context) (*Result, error) {
	return r.runLake(ctx, "build")
}

// BuildTarget runs `lake build <target>` in the work directory.
func (r *Runner) BuildTarget(ctx context.Context, target string) (*Result, error) {
	return r.runLake(ctx, "build", target)
}

// Check runs `lake env lean --run <file>` to check a specific file.
func (r *Runner) Check(ctx context.Context, file string) (*Result, error) {
	return r.runLake(ctx, "env", "lean", file)
}

// Clean removes build artifacts.
func (r *Runner) Clean(ctx context.Context) (*Result, error) {
	return r.runLake(ctx, "clean")
}

// runLake executes a lake command with timeout.
func (r *Runner) runLake(ctx context.Context, args ...string) (*Result, error) {
	// Apply timeout if not already set in context
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}

	start := time.Now()

	cmd := exec.CommandContext(ctx, "lake", args...)
	cmd.Dir = r.WorkDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(start)

	result := &Result{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: duration,
	}

	// Check for timeout
	if ctx.Err() == context.DeadlineExceeded {
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	// Check for other context cancellation
	if ctx.Err() == context.Canceled {
		result.ExitCode = -1
		return result, ctx.Err()
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("executing lake: %w", err)
		}
	} else {
		result.Success = true
		result.ExitCode = 0
	}

	// Parse diagnostics from stderr
	result.Diagnostics = parseDiagnostics(result.Stderr)

	return result, nil
}

// parseDiagnostics extracts diagnostic messages from Lean output.
func parseDiagnostics(output string) []Diagnostic {
	var diagnostics []Diagnostic

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Lean diagnostic format: file:line:col: severity: message
		// Example: Foo.lean:10:5: error: unknown identifier 'x'

		// Simple parsing - look for error/warning patterns
		var severity string
		if strings.Contains(line, ": error:") {
			severity = "error"
		} else if strings.Contains(line, ": warning:") {
			severity = "warning"
		} else if strings.Contains(line, ": info:") {
			severity = "info"
		} else {
			continue
		}

		diag := Diagnostic{
			Severity: severity,
			Message:  line,
		}

		// Try to extract file:line:col
		parts := strings.SplitN(line, ":", 4)
		if len(parts) >= 4 {
			diag.File = parts[0]
			fmt.Sscanf(parts[1], "%d", &diag.Line)
			fmt.Sscanf(parts[2], "%d", &diag.Column)
		}

		diagnostics = append(diagnostics, diag)
	}

	return diagnostics
}

// WriteFile writes content to a file in the work directory.
func (r *Runner) WriteFile(relativePath, content string) error {
	fullPath := filepath.Join(r.WorkDir, relativePath)

	// Ensure directory exists
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	// Write atomically: write to temp, then rename
	tmpPath := fullPath + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing temp file: %w", err)
	}

	if err := os.Rename(tmpPath, fullPath); err != nil {
		os.Remove(tmpPath) // Clean up on failure
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}

// HasErrors returns true if the result contains any error diagnostics.
func (r *Result) HasErrors() bool {
	for _, d := range r.Diagnostics {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}

// ErrorMessages returns all error messages from diagnostics.
func (r *Result) ErrorMessages() []string {
	var msgs []string
	for _, d := range r.Diagnostics {
		if d.Severity == "error" {
			msgs = append(msgs, d.Message)
		}
	}
	return msgs
}
