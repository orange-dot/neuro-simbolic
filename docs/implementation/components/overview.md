# Components (list)

This is an initial list of components needed to implement a proof-driven neuro-symbolic system. Each component can have its own file if needed.

## Core components

1. **Spec language and parser** (`spec-language-parser.md`)
   - Formal language for specifications, invariants, and goals.
   - Parsing into a typed internal representation.

2. **Synthetic theorem/test generator** (`synthetic-theorem-generator.md`)
   - Creates formal test cases and edge-case specifications.
   - Focus on coverage of the specification space.

3. **Proof engine / verifier** (`proof-engine.md`)
   - Integration with Lean/Coq/SMT or a minimal ATP.
   - Verification of candidates and transformations.

4. **Knowledge representation layer** (`knowledge-representation-layer.md`)
   - Algebraic/compositional structures or a knowledge graph.
   - Typed relations and semantic links.

5. **Self-improvement / rewrite engine** (`rewrite-engine.md`)
   - Proposes transformations, accepts only provable ones.
   - Stores proof traces and rationale.

6. **Evaluator and metrics layer** (`evaluator-metrics.md`)
   - Metrics: provable improvements, complexity, reliability.
   - Acceptance criteria for changes.

7. **Artifact store** (`artifact-store.md`)
   - Versions of specs, proofs, transformations, and results.
   - Reproducibility and audit trail.

8. **Orchestrator / workflow runner** (`orchestrator.md`)
   - Workflow management: generate spec → prove → accept.

9. **Domain adapters** (`domain-adapters.md`)
   - Customized layers for robotics, program synthesis, mathematics.

10. **Observability** (`observability.md`)
    - Logs, metric reports, proof pipeline tracing.

## Minimal MVP set

- Spec language + parser
- Synthetic theorem generator
- Proof engine (minimal integration)
- Self-improvement loop (toy)
- Artifact store and audit trail
