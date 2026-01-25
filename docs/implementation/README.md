# Implementation documentation (structure)

This is a working area for implementation planning, without code. The focus is on components, systems, interfaces, and quality criteria.

## Folders

- `components/` - individual components and their responsibilities
- `systems/` - larger system units and workflows
- `interfaces/` - APIs/contracts between components
- `data/` - data formats, schemas, and flows
- `experiments/` - POC/benchmark plans
- `governance/` - verification, audit, safety policies
- `quality/` - metrics, test strategies, acceptance criteria

## Key docs

- `components/overview.md` - component list
- `components/spec-language-parser.md`
- `components/synthetic-theorem-generator.md`
- `components/proof-engine.md`
- `components/knowledge-representation-layer.md`
- `components/rewrite-engine.md`
- `components/evaluator-metrics.md`
- `components/artifact-store.md`
- `components/orchestrator.md`
- `components/domain-adapters.md`
- `components/observability.md`
- `systems/overview.md` - system list
- `systems/self-improvement-pipeline.md`
- `systems/theorem-generation-pipeline.md`
- `systems/knowledge-update-system.md`
- `systems/evaluation-benchmarking-system.md`
- `systems/governance-safety-system.md`
- `interfaces/overview.md` - contract skeletons
- `interfaces/lean-dsl.md` - embedded Lean DSL interface
- `interfaces/ir-schema.md` - IR stub schema
- `interfaces/ir-example.json` - IR example
- `interfaces/ir-example-non-auto.json` - IR example (non-auto)
- `data/overview.md` - core data types and flows
- `data/proof-artifacts.md` - Lean proof artifact format
- `experiments/overview.md` - POC plan
- `governance/overview.md` - policies and safety
- `quality/overview.md` - metrics and acceptance criteria
- `proof-style-guide.md` - allowed tactics and proof conventions
- `validation-runner.md` - validation CLI workflow (design)
- `mvp.md` - minimal proof-of-concept specification
- `../../validation/` - Lean 4 `lake` project
- `../../scripts/validate.ps1` - tiny validation/bundling script
- `../../scripts/translate-ir.ps1` - IR → Lean translation stub

## Folder structure (tree)

```
docs/implementation/
  README.md
  components/
    overview.md
    spec-language-parser.md
    synthetic-theorem-generator.md
    proof-engine.md
    knowledge-representation-layer.md
    rewrite-engine.md
    evaluator-metrics.md
    artifact-store.md
    orchestrator.md
    domain-adapters.md
    observability.md
  systems/
    overview.md
    self-improvement-pipeline.md
    validation-system.md
    theorem-generation-pipeline.md
    knowledge-update-system.md
    evaluation-benchmarking-system.md
    governance-safety-system.md
  interfaces/
    overview.md
    lean-dsl.md
    ir-schema.md
    ir-example.json
    ir-example-non-auto.json
  data/
    overview.md
    proof-artifacts.md
  experiments/
    overview.md
  governance/
    overview.md
  quality/
    overview.md
  lean/
    README.md
    SpecDSL.lean
    Specs/
      Arithmetic.lean
    Candidates/
      StepTowardGoal.lean
    Proofs/
      StepTowardGoal.lean
  proof-style-guide.md
  validation-runner.md
  mvp.md
validation/
  lakefile.lean
  lean-toolchain
  Validation.lean
  Validation/
    SpecDSL.lean
    Specs/
      Arithmetic.lean
      NonAuto.lean
    Candidates/
      StepTowardGoal.lean
      Double.lean
    Proofs/
      StepTowardGoal.lean
      DoubleFail.lean
    ValidationRuns/
      ArithmeticStepTowardGoal.lean
      NonAutoDoubleFail.lean
    Generated/
      .gitkeep
scripts/
  validate.ps1
  translate-ir.ps1
```

## Next step

Fill each section with concrete decisions and minimal specifications.
