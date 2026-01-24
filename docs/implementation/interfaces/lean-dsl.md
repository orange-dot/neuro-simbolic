# Lean DSL (embedded) - validation interface

This document defines the initial embedded DSL in Lean 4 used to express specs, candidates, and proof obligations.

## Goals

- Keep v1 minimal and readable inside Lean.
- Allow deterministic translation from spec IR to Lean declarations.
- Make proof obligations explicit and checkable by the Lean kernel.

## Non-goals (v1)

- Full external DSL with custom syntax.
- Advanced automation beyond a small tactic set.

## Core constructs (conceptual)

The DSL is defined as Lean structures and predicates.

```
structure Spec where
  State  : Type
  inv    : State -> Prop
  goal   : State -> Prop
  step   : State -> State -> Prop
  metric : State -> Nat

structure Candidate (S : Spec) where
  transform : S.State -> S.State
```

## Proof obligations

Each candidate must provide proofs for:

- `preserves_inv`: for all `s`, `inv s -> inv (transform s)`
- `respects_step`: for all `s`, `inv s -> step s (transform s)`
- `metric_nonincreasing`: for all `s`, `inv s -> metric (transform s) <= metric s`
- `achieves_goal` or `goal_progress`: depends on domain

Example pattern:

```
theorem preserves_inv (S : Spec) (c : Candidate S) :
  forall s, S.inv s -> S.inv (c.transform s) := by
  -- proof here
```

## Tactics and automation (v1)

- Allow basic tactics such as `simp` and small domain-specific lemmas.
- Avoid heavy automation to keep proofs auditable.
- If mathlib is used, document the exact version and tactic set.

## File layout (proposed)

- `Specs/<name>.lean` - spec definitions
- `Candidates/<name>.lean` - candidate transformations
- `Proofs/<name>.lean` - proof obligations and proofs

Prototype location:
- `validation/` (Lean `lake` project)

## Open questions

- Which minimal metric predicate should be built into the DSL?
- Should `Spec` include transitions or only invariants and goals?
