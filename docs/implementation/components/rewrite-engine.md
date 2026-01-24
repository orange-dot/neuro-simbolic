# Component: Rewrite engine

## Purpose
Propose transformations and submit them for proof validation.

## Responsibilities
- Generate candidate rewrites.
- Rank candidates by expected improvement.
- Pass candidates to the proof engine.

## Inputs and outputs
- Input: spec IR, current artifact, knowledge context.
- Output: transformation candidates.

## Dependencies
- Proof engine.
- Evaluation metrics.

## Acceptance criteria (initial)
- Produces at least one valid rewrite in a toy domain.
- Does not accept changes without a proof.

## Open questions
- Which heuristics are allowed without violating proof-first design?
- How to bound search space for rewrites?
