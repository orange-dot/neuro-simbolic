# Component: Proof engine (Lean 4)

## Purpose
Verify candidates against specifications and produce Lean proof artifacts.

## Responsibilities
- Embed a minimal DSL in Lean 4 and translate specs/candidates into Lean definitions.
- Generate proof obligations for each candidate.
- Run the Lean 4 kernel to check proofs.
- Return proof artifacts and diagnostics.

## Inputs and outputs
- Input: spec IR, candidate, context, Lean environment.
- Output: proof object (Lean), proof log, or failure diagnostics.

## Dependencies
- Spec language/IR.
- Lean 4 toolchain (optionally mathlib).
- Translation layer from IR to Lean modules.

## Acceptance criteria (initial)
- Verifies a small set of toy theorems via Lean 4 kernel.
- Emits machine-readable proof artifacts with metadata.

## Open questions
- Embedded Lean DSL vs external DSL compiled to Lean?
- How to encode proof artifacts for reuse and compositionality?
- Which minimal tactics are allowed in v1?
