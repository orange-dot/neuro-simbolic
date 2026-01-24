# Component: Synthetic theorem generator

## Purpose
Generate formal test cases and edge-case specifications derived from a spec.

## Responsibilities
- Produce candidate theorems and boundary conditions.
- Ensure coverage of key constraints and invariants.
- Emit reproducible generation artifacts.

## Inputs and outputs
- Input: spec IR and generator config.
- Output: theorem set with metadata (seed, coverage tags).

## Dependencies
- Spec language/IR.
- Coverage metrics and constraints.

## Acceptance criteria (initial)
- Generates a minimal theorem set for a toy spec.
- Reproducible output from fixed seeds.

## Open questions
- How to define coverage for formal specifications?
- When should generators be domain-specific?
