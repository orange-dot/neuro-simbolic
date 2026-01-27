# IR schema (minimal)

This JSON schema is used by `scripts/translate-ir.ps1` to generate Lean code under `validation/Validation/Generated/`.

## Top-level

```
{
  "spec": { ... },
  "candidate": { ... },
  "proof": { ... }
}
```

## spec

Required fields:

- `name`: Lean identifier for the spec (e.g. `Arithmetic`)
- `state`: Lean type (default: `Nat`)
- `inv`: predicate AST
- `goal`: predicate AST
- `step`: predicate AST (expects `s` and `s'`)
- `metric`: expression AST

## candidate

Required fields:

- `name`: Lean identifier for the candidate (e.g. `StepTowardGoal`)
- `transform`: expression AST (expects `s`)

## proof

Required fields:

- `name`: Lean identifier for the proof module (e.g. `StepTowardGoal`)
- `auto`: boolean (must be `true` for now; auto-proofs only)

## Expression AST (supported)

- `{ "var": "s" }`
- `{ "nat": 0 }`
- `{ "bool": true }`
- `{ "add": [expr, expr] }`
- `{ "mul": [expr, expr] }`
- `{ "div": [expr, expr] }`
- `{ "mod": [expr, expr] }`
- `{ "pow": [expr, expr] }`
- `{ "sub": [expr, expr] }`
- `{ "min": [expr, expr] }` (Nat-only)
- `{ "max": [expr, expr] }` (Nat-only)
- `{ "pred": expr }`
- `{ "succ": expr }`
- `{ "if": [pred, expr, expr] }`

## Predicate AST (supported)

- `{ "true": true }`
- `{ "false": true }`
- `{ "eq": [expr, expr] }`
- `{ "ne": [expr, expr] }`
- `{ "le": [expr, expr] }`
- `{ "lt": [expr, expr] }`
- `{ "ge": [expr, expr] }`
- `{ "gt": [expr, expr] }`
- `{ "imp": [pred, pred] }`
- `{ "iff": [pred, pred] }`
- `{ "and": [pred, pred, ...] }`
- `{ "or": [pred, pred, ...] }`
- `{ "not": pred }`
- `{ "if": [pred, pred, pred] }`

## Example (auto-proof)

```
{
  "spec": {
    "name": "Arithmetic",
    "state": "Nat",
    "inv": { "true": true },
    "goal": { "eq": [ { "var": "s" }, { "nat": 0 } ] },
    "step": { "eq": [ { "var": "s'" }, { "pred": { "var": "s" } } ] },
    "metric": { "var": "s" }
  },
  "candidate": {
    "name": "StepTowardGoal",
    "transform": { "pred": { "var": "s" } }
  },
  "proof": {
    "name": "StepTowardGoal",
    "auto": true
  }
}
```

The translator generates:
- `validation/Validation/Generated/<SpecName>.lean`
- `validation/Validation/Generated/<CandidateName>.lean`
- `validation/Validation/Generated/<ProofName>.lean`
- `validation/Validation/Generated/Run.lean`

## Example (non-auto, expected to fail)

See `docs/implementation/interfaces/ir-example-non-auto.json` for an IR sample that violates auto-proof assumptions.

## Current auto-proof limitations

- `inv` must be `True`
- `step` must be `s' = <transform>`
- `metric` must be `s` (with `pred` or `sub` transform) or a constant `nat`
- For `metricDecreasesUnlessGoal`, auto-proof currently requires `goal = True`, or `goal = (s = 0)` with `metric = s` and `transform = pred`
