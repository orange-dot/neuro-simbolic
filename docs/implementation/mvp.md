# MVP specification (draft)

## Goal
Demonstrate a proof-driven loop in a toy domain with reproducible artifacts.

## Scope (v1)
- Spec language (embedded Lean 4 DSL)
- Synthetic theorem generator
- Proof engine (Lean 4 kernel)
- Rewrite engine (toy)
- Evaluator/metrics
- Artifact store
- Orchestrator

## Success criteria
- At least one end-to-end run that produces an accepted, proven improvement.
- All artifacts are stored with an audit trail.
- MetricReports exist for every candidate.

## Demo flow
1. Provide a small spec (toy arithmetic domain).
2. Generate theorem candidates.
3. Prove at least one candidate in Lean 4.
4. Accept the transformation based on proof + metrics.
5. Store artifacts and show the trace.

## Open questions
- Which toy domain provides the cleanest proof loop?
- How minimal can the embedded Lean DSL be while still useful?
