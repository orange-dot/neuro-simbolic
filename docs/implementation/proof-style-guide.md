# Proof style guide (v1)

This guide defines allowed tactics and conventions for Lean 4 proofs in v1.

## Allowed tactics (v1)

- `intro`, `intros`
- `exact`
- `apply`
- `simp` (with explicit lemma list when possible)
- `cases`
- `constructor`
- `rfl`

## Disallowed (v1)

- `admit`, `sorry`
- `simp?`, `aesop`, heavy automation
- Unbounded search tactics

## Style rules

- Keep proofs short and auditable.
- Prefer explicit lemmas over global rewrites.
- Avoid rewriting across unrelated domains.
- Document any non-trivial lemma used.

## Proof review checklist

- Is the obligation stated clearly in the DSL?
- Does the proof avoid non-deterministic automation?
- Are assumptions explicit and minimal?
- Is the artifact reproducible?
