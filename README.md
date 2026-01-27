# Neuro-Symbolic AI Framework

A proof-driven approach to machine intelligence where **every self-improvement must be formally verified**.

## What This Is

An AI framework that combines:
- **Go** for the core engine (~90 source files)
- **Lean 4** for mathematical proofs (~70 theorem files)
- **LLM integration** for candidate generation

The system only accepts changes to itself that come with machine-checkable proofs of correctness.

## Key Technical Components

| Component | Purpose |
|-----------|---------|
| **E-graph Engine** | Equality saturation for term optimization |
| **CEGIS Synthesis** | Counterexample-guided program synthesis |
| **Rewrite Engine** | Verified term transformations |
| **Knowledge Graph** | Compositional knowledge representation |
| **Lean 4 Bridge** | Exports to proof assistant for verification |
| **Anti-hack Verification** | Dual validation to prevent reward hacking |

## Architecture

```
internal/
├── egraph/      # E-graph equality saturation
├── synthesis/   # CEGIS loop implementation
├── rewrite/     # Term rewriting rules & engine
├── knowledge/   # Knowledge graph with query system
├── lean/        # Lean 4 code generation & runner
├── verify/      # Anti-hack dual validation
├── evolution/   # Genetic operators for improvement
├── category/    # Category theory abstractions (functors, transfer)
├── llm/         # LLM candidate generation
└── pipeline/    # Orchestration layer

validation/      # Lean 4 proofs (lake project)
```

## Quick Start

```bash
# Run all tests
go test ./...

# Validate Lean proofs
cd validation && lake build
```

## Technical Highlights

**E-graph saturation** with union-find for efficient equivalence class management.

**CEGIS loop** that iteratively refines candidates against counterexamples until a provably correct solution is found.

**Category-theoretic transfer** for moving proofs between equivalent domains.

**Tamper-resistant audit trail** with cryptographic hashing for improvement history.

## Project Status

Active research implementation. Core components are functional with tests. The Lean 4 validation layer successfully verifies generated proofs for arithmetic operations.

## Documentation

- `docs/init/mathematical-machine-intelligence-framework.md` - foundational concepts
- `docs/architecture-brief.md` - system design
- `docs/implementation/` - implementation details

## License

AGPL-3.0 - Open research, non-commercial focus.
