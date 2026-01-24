# Component: Artifact store

## Purpose
Persist versioned specs, proofs, and transformation artifacts.

## Responsibilities
- Store and retrieve artifacts with metadata.
- Provide immutable history and audit trail.
- Enable reproducible builds.

## Inputs and outputs
- Input: artifact packages (spec + proof + metadata).
- Output: versioned records and retrieval APIs.

## Dependencies
- Storage backend.
- Artifact schema.

## Acceptance criteria (initial)
- Stores and retrieves artifacts deterministically.
- Preserves full history without mutation.

## Open questions
- File-based vs database storage for v1?
- How to represent proof objects compactly?
