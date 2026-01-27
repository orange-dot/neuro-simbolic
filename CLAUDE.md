# Project: Neuro-Symbolic AI Framework

A mathematical, proof-driven approach to machine intelligence. Go-based implementation with Lean 4 validation.

## Quick Reference

- **Language**: Go 1.25+, Lean 4 for proofs
- **Module**: `github.com/neurosymbolic/validator`
- **Build**: `go build ./...`
- **Test**: `go test ./...`
- **Validate proofs**: `cd validation && lake build`

## Architecture Overview

```
internal/
├── egraph/      # E-graph equality saturation engine
├── proof/       # Proof representation and verification
├── synthesis/   # CEGIS-based synthesis
├── rewrite/     # Term rewriting rules
├── ir/          # Intermediate representation
├── lean/        # Lean 4 integration
├── llm/         # LLM candidate generation
├── knowledge/   # Knowledge graph
├── pipeline/    # Proof-driven improvement pipeline
├── improvement/ # Self-improvement logic
├── store/       # Persistence layer
├── cache/       # Caching utilities
├── metrics/     # Performance metrics
└── audit/       # Audit logging
```

## Coding Standards

### Go Conventions
- Use standard Go formatting (`gofmt`)
- Error handling: always check errors, wrap with context using `fmt.Errorf("context: %w", err)`
- Prefer table-driven tests
- Package names: single lowercase word, no underscores
- Interfaces: define where used, not where implemented

### Naming
- Use "neuro-symbolic" (hyphenated) in documentation
- Use "Godel" (ASCII) not "Gödel"
- E-graph, not egraph in docs (but `egraph` for package names)

### Testing
- Run `go test ./...` before committing
- Tests live in `*_test.go` files alongside code
- Use subtests for table-driven tests: `t.Run(name, func(t *testing.T) {...})`

## Common Patterns

### E-graph Operations
```go
// Adding terms to e-graph
id := eg.Add(term)

// Running saturation
eg.Saturate(rules, maxIterations)

// Extracting best term
best := eg.Extract(id, costFn)
```

### Proof Construction
```go
// Proofs are trees with steps
proof := &Proof{
    Steps: []ProofStep{...},
    Conclusion: theorem,
}
```

### CEGIS Loop
```go
// Counterexample-guided synthesis
for {
    candidate := synthesize(spec, counterexamples)
    if verify(candidate, spec) {
        return candidate
    }
    ce := findCounterexample(candidate, spec)
    counterexamples = append(counterexamples, ce)
}
```

## Known Issues / Gotchas

- E-graph union-find: always use `Find()` before comparing e-class IDs
- Lean IR translation: escape special characters in term names
- LLM prompts: keep context under token limits, prefer structured output

## What NOT to Do

- Don't modify proof structures after verification
- Don't assume e-class IDs are stable across mutations
- Don't skip error handling in pipeline stages
- Don't use `panic()` except for truly unrecoverable programmer errors

## File Locations

- Main entry: `cmd/`
- Core logic: `internal/`
- Lean proofs: `validation/`
- Scripts: `scripts/`
- Docs: `docs/`

## Dependencies

Minimal external deps. Check `go.mod` for current state.

## Workflow Tips

1. **Plan first**: Use `/plan` for non-trivial changes
2. **Test incrementally**: Run tests after each significant change
3. **Verify proofs**: Changes to `internal/proof/` or `internal/lean/` should trigger Lean validation
4. **Use subagents**: Delegate exploration and testing to subagents for complex tasks
