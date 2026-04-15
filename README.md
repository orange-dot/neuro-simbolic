# Neuro-Symbolic AI Framework

A proof-driven approach to machine intelligence where **every self-improvement must be formally verified**.

## Current Status

- the core Go engine is real and has broad package-level test coverage
- the Lean validation layer exists and remains an explicit second track
- some packages are environment-heavy and are not part of the default smoke path
- the repo is still research-first, but it now has a clearer public proof path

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

## Canonical Smoke Path

```bash
bash scripts/smoke.sh
```

This smoke path covers the core Go engine and intentionally excludes packages
that currently depend on extra network, socket, or Lean environment setup.

## Optional Proof Path

```bash
cd validation && lake build
```

## Quick Start

```bash
bash scripts/smoke.sh
```

## Technical Highlights

**E-graph saturation** with union-find for efficient equivalence class management.

**CEGIS loop** that iteratively refines candidates against counterexamples until a provably correct solution is found.

**Category-theoretic transfer** for moving proofs between equivalent domains.

**Tamper-resistant audit trail** with cryptographic hashing for improvement history.

## Project Status

Active research implementation. Core components are functional, but the repo is
not "all environments green by default" yet. The Lean 4 validation layer
verifies a real slice, while the default public smoke path stays on the
environment-light core packages.

### Alignment Status (Paper ↔ Code)

See [`docs/svm-paper-alignment-report-2.md`](docs/svm-paper-alignment-report-2.md) for the current paper-to-code alignment snapshot.

**Current State (63 benchmark specs):**
- Domains: nat (50), list (5), pair (3), bool (5)
- Anti-hack mechanisms: 5 rules implemented with template-matching empirical signal
- Selection: Combined tournament + novelty (70/30 default)
- Architecture: Full adapter chain validated by integration tests

**Remaining Gaps:**
| Gap | Priority | Status |
|-----|----------|--------|
| Top-level evolution runner executable | High | Adapter chain exists, needs wiring |
| Medium/hard boolean specs | Medium | Only easy bool specs exist |
| Behavioral novelty in fitness | Medium | Computed but not used |
| Rule set implementations | Low | Genome references missing modules |
| Evaluation result artifacts | Low | No committed results/plots |

## Documentation

- `docs/README.md` - documentation entrypoint
- `docs/architecture-brief.md` - system design
- `docs/implementation/README.md` - implementation details
- `docs/paper/README.md` - source paper materials
- `docs/generated/README.md` - generated outputs

## Known Limits

- `cmd/evolver` and `cmd/visualize` pull in extra terminal/dashboard dependencies
- the Lean/integration story still needs a fully reproducible default environment
- some integration tests need capabilities that are intentionally outside the default smoke path

## Development

See [`DEVELOPMENT.md`](DEVELOPMENT.md) for the smoke path and artifact policy.

## License

AGPL-3.0 - Open research, non-commercial focus.
