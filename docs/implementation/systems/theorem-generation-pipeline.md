# System: Synthetic theorem generation pipeline

## Purpose
Generate formal tests and edge cases to drive proofs and evaluation.

## Workflow
- Read spec IR.
- Generate theorem candidates and edge cases.
- Tag coverage and constraints.

## Inputs and outputs
- Input: spec IR and generator config.
- Output: theorem set with metadata.

## Dependencies
- Spec language and theorem generator.

## Acceptance criteria (initial)
- Reproducible theorem set with coverage tags.
