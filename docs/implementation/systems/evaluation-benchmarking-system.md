# System: Evaluation and benchmarking system

## Purpose
Compare system performance across transformations and baselines.

## Workflow
- Run baseline and candidate pipelines.
- Collect MetricReports.
- Aggregate improvement metrics.

## Inputs and outputs
- Input: candidates, baseline artifacts.
- Output: benchmark reports.

## Dependencies
- Evaluator/metrics layer.
- Artifact store.

## Acceptance criteria (initial)
- Produces a minimal benchmark report for a toy domain.
