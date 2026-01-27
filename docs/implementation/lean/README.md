# Lean 4 validation prototype (embedded DSL)

These files are minimal, illustrative Lean 4 snippets for the validation system. A real `lake` project now exists at `validation/`; treat this folder as a reference snapshot.

## Layout

- `SpecDSL.lean` - embedded DSL (Spec, Candidate, obligations)
- `Specs/Arithmetic.lean` - toy spec
- `Candidates/StepTowardGoal.lean` - toy candidate
- `Proofs/StepTowardGoal.lean` - proof obligations

## Notes

- Keep this small and auditable for v1.
- Avoid heavy automation or advanced tactics.
- Include a progress obligation (metric decreases unless already at goal).
