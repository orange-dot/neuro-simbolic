# System: Validation system (Lean 4)

## Purpose
Provide a deterministic proof-checking pipeline for candidates against specs.

## Workflow

1. Translate spec IR into Lean `Spec` declaration.
2. Translate candidate into Lean `Candidate` definition.
3. Generate proof obligations (theorems).
4. Run Lean 4 kernel to check proofs.
5. Persist proof artifacts and metadata.

## Inputs and outputs

- Input: spec IR, candidate, proof scripts (if any), Lean environment.
- Output: proof artifacts, diagnostics, and validation status.

## Dependencies

- Embedded Lean DSL (`interfaces/lean-dsl.md`).
- Proof engine component.
- Artifact store.
- Proof style guide (`proof-style-guide.md`).

## Acceptance criteria (initial)

- Deterministic validation in a toy domain.
- Proof artifacts stored for every run.
