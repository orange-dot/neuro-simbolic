# System: Proof-driven self-improvement pipeline

## Purpose
Coordinate the full loop from specification to proven improvement.

## Workflow
- Ingest spec and constraints.
- Generate candidates.
- Validate candidates via proof engine.
- Evaluate metrics and accept improvements.
- Store artifacts and update knowledge.

## Inputs and outputs
- Input: spec, constraints, generator settings.
- Output: accepted artifacts and proof traces.

## Dependencies
- Spec language, theorem generator, proof engine, evaluator, artifact store.

## Acceptance criteria (initial)
- One successful end-to-end run in a toy domain.
