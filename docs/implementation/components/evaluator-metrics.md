# Component: Evaluator and metrics layer

## Purpose
Quantify improvements and enforce acceptance criteria.

## Responsibilities
- Compute metrics before and after transformations.
- Decide acceptance based on provable improvement.
- Emit MetricReport artifacts.

## Inputs and outputs
- Input: candidate, proof result, baseline metrics.
- Output: MetricReport and acceptance decision.

## Dependencies
- Proof engine outputs.
- Metric definitions.

## Acceptance criteria (initial)
- Produces a MetricReport for each candidate.
- Rejects changes without improvement proof.

## Open questions
- Which metrics are mandatory for v1?
- How to compare improvements across different domains?
