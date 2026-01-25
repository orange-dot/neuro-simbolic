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
    "goal": { "if": [ { "le": [ { "var": "s" }, { "nat": 1 } ] }, { "true": true }, { "gt": [ { "var": "s" }, { "nat": 1 } ] } ] },
    "step": { "eq": [ { "var": "s'" }, { "sub": [ { "var": "s" }, { "nat": 1 } ] } ] },
    "metric": { "nat": 0 }
  },
  "candidate": {
    "name": "StepTowardGoal",
    "transform": { "sub": [ { "var": "s" }, { "nat": 1 } ] }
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
