# Validation runner (Lean 4)

This document describes the current minimal validation workflow using Lean 4 and its artifact outputs.

## Tooling assumptions

- Lean 4 installed via `elan`.
- A `lake` project exists under `validation/`.
- `mathlib` is optional; keep v1 minimal.

## Proposed CLI flow (v1)

1. Translate spec IR to Lean files:
   - `validation/Validation/Generated/<SpecName>.lean`
   - `validation/Validation/Generated/<CandidateName>.lean`
   - `validation/Validation/Generated/<ProofName>.lean`
   - `validation/Validation/Generated/Run.lean`
   - Script: `scripts/translate-ir.ps1 -IrPath docs/implementation/interfaces/ir-example.json`

2. Run Lean build for a specific pair:
   - `lake build Validation.ValidationRuns.ArithmeticStepTowardGoal`
   - or `lake build Validation.Generated.Run` (IR-driven)

3. Collect outputs:
   - Lean build logs
   - Proof artifacts (`proof.lean`, hashes, status)
   - Generated run module (`run.lean`, if IR-driven)
   - Metadata JSON

## Expected outputs

- `status`: `proved` | `failed` | `undecided`
- `lean_version`: Lean 4 version
- `proof_hash`: hash of proof file
- `spec_hash`: hash of spec file

## Tiny validation script

See `scripts/validate.ps1`. It:
- Runs `lake build` for a specific module in `validation/`
- Bundles `spec.lean`, `candidate.lean`, `proof.lean`
- Writes `metadata.json` and `build.log`
See `scripts/translate-ir.ps1` for the IR → Lean generator (auto-proof only).
IR schema: `docs/implementation/interfaces/ir-schema.md`.

Examples:
```
scripts/validate.ps1 -Spec Arithmetic -Candidate StepTowardGoal -Proof StepTowardGoal
scripts/validate.ps1 -IrPath docs/implementation/interfaces/ir-example.json
scripts/validate.ps1 -IrPath docs/implementation/interfaces/ir-example-non-auto.json  # expected to fail
lake build Validation.ValidationRuns.NonAutoDoubleFail  # intentionally failing proof
```

## Minimal script shape (conceptual)

```
validate --spec spec.ir --candidate cand.ir --out artifacts/
```

## Notes

- Validation is deterministic: same inputs produce the same proof status.
- No changes are accepted without a proof.
- IR auto-proofs are limited; see `docs/implementation/interfaces/ir-schema.md`.
