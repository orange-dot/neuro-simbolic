# Component: Orchestrator

## Purpose
Coordinate the end-to-end workflow across components.

## Responsibilities
- Trigger spec ingestion and theorem generation.
- Schedule proof validation and evaluation.
- Coordinate acceptance and storage.

## Inputs and outputs
- Input: workflow configuration, spec inputs.
- Output: run logs, artifacts, and status.

## Dependencies
- All core components.
- Logging and observability.

## Acceptance criteria (initial)
- Can run a full toy pipeline end-to-end.
- Produces a reproducible run log.

## Open questions
- Should orchestration be synchronous or event-driven in v1?
- How to isolate failures per stage?
