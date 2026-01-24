# Proof artifacts (Lean 4)

Defines what is stored after validation.

## Artifact bundle (conceptual)

- `spec.lean` - spec declarations
- `candidate.lean` - candidate transform
- `proof.lean` - proof obligations and proofs
- `run.lean` - generated import module (IR stub, optional)
- `metadata.json` - provenance and status
- `build.log` - Lean build output (optional)
- `ir.json` - original IR input (optional)

## Metadata fields (draft)

- `id`: unique artifact id
- `spec_hash`: hash of spec inputs
- `candidate_hash`: hash of candidate inputs
- `lean_version`: Lean 4 version
- `mathlib_version`: optional mathlib version
- `status`: `proved` | `failed` | `undecided`
- `timestamp`: ISO-8601
- `notes`: optional free text

## Storage expectations

- Immutable, append-only.
- Reproducible build of proof objects from inputs.
