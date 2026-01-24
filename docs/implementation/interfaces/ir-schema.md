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
- `{ "add": [expr, expr] }`
- `{ "pred": expr }`
- `{ "succ": expr }`

## Predicate AST (supported)

- `{ "true": true }`
- `{ "eq": [expr, expr] }`
- `{ "le": [expr, expr] }`
- `{ "and": [pred, pred, ...] }`

## Example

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

## Current auto-proof limitations

- `inv` must be `True`
- `step` must be `s' = <transform>`
- `metric` must be `s` (with `pred` transform) or a constant `nat`
