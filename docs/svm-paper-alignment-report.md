# SVM Paper ↔ Code Alignment Report (2026-01-27)

## Scope
- Paper: `docs/paper/svm-paper.tex`
- Code: repository as of this run (no code or paper edits; report-only update).
- Focus: architecture, operators, anti-hack mechanisms, genome representation, verification pipeline, benchmarks/evaluation claims.

## Summary
- Major improvement: end‑to‑end adapter chain now exists (Orchestrator → OrchestrationVerifier → LoopValidator), aligning the paper’s architecture with runnable code.
- Benchmark suite now includes 50 JSON specs and a CLI runner, partially matching the paper’s evaluation setup.
- Remaining gaps: empirical-vs-formal anti‑hack signal is not truly empirical, novelty is capability-based rather than behavioral, and the spec suite does not cover the non‑numeric domains listed in the paper.

## Alignment Matrix
Legend: **[aligned]** fully matches, **[partial]** implemented but incomplete/variant, **[missing]** absent, **[diverges]** materially different.

| Paper claim / section | Code artifacts | Status | Notes |
|---|---|---|---|
| Architecture: Evolution → Improvement → Lean verification → Anti‑hack → Archive | `internal/evolution`, `internal/improvement`, `internal/pipeline`, `internal/verify`, `internal/evolution/loop_validator.go`, `internal/synthesis/orchestration_verifier.go` | **[partial→aligned]** | Adapter chain now exists; wiring is possible but not provided in a top‑level runner. |
| MAP‑Elites archive & niche buckets | `internal/evolution/archive.go` | **[aligned]** | Buckets match success/complexity/novelty; elite size default 5. |
| Proof‑based fitness + certificates | `internal/evolution/fitness.go`, `internal/verify/certificate.go` | **[partial]** | Structure matches, but no explicit proof‑reuse detection; proof hash not verified on reuse. |
| Anti‑hack rules (5 mechanisms) | `internal/verify/antihack.go` | **[partial]** | Rule set exists; empirical score is derived from formal success, so rule 2 is ineffective. |
| Selection strategies (tournament, novelty, MAP‑Elites, combined) | `internal/evolution/selection.go` | **[partial]** | Combined strategy described in paper is not implemented as an orchestrator. |
| Mutation & adaptive rate | `internal/evolution/mutation.go` | **[partial]** | Adaptive formula differs; mutation details are coarse vs. paper’s distributions. |
| Crossover operators (uniform, blend) | `internal/evolution/crossover.go`, `internal/genome/*` | **[aligned]** | Uniform and blend behavior matches description. |
| Genome representation (Loop/Rules/Prompt/Strategy) | `internal/genome/*.go` | **[partial]** | Field sets and ranges differ; PromptGenome lacks SpecTemplate; Rule sets include names without implementations. |
| Knowledge reuse | `internal/knowledge`, `internal/cache`, `internal/improvement` | **[partial]** | Graph/similarity cache exists; not wired into LoopValidator default factory. |
| Benchmark suite (50 specs) | `benchmarks/specs/*.json`, `benchmarks/suite.go`, `cmd/benchmark` | **[partial→aligned]** | 50 specs exist; domains are almost entirely numeric (no list ops as claimed). |
| Implementation size (~32k LoC, 22 packages) | repo‑wide Go counts | **[diverges]** | Current: 28,515 Go LOC, 26 package dirs (95 .go files). |
| Evaluation results (figures, tables) | `experiment/`, `benchmarks/`, generated Lean files | **[partial]** | Suite runner exists, but no stored results or scripts for paper figures. |

## Detailed Findings

### 1) Architecture wiring
- **New alignment:** The adapter chain exists and composes cleanly:
  - `pipeline.Orchestrator` → `synthesis.OrchestrationVerifier` → `evolution.LoopValidator` → `evolution.FitnessEvaluator`.
- **Gap:** There is no top‑level executable that wires the entire evolution loop to the new validators (only tests and a benchmark CLI). A user must manually assemble and run the full pipeline.

### 2) Improvement loop ↔ verifier integration
- `synthesis.Verifier` now accepts `(spec, candidate)` and `improvement.Loop` passes the active spec to `Verify`, matching the paper’s formulation.
- `LoopValidator` builds the initial candidate from `spec.Step`, which is not described in the paper (implementation detail).

### 3) Benchmark suite and evaluation claims
- **New alignment:** `benchmarks/specs` contains exactly 50 JSON specs; `benchmarks.Suite` loads and runs them; `cmd/benchmark` provides a CLI runner.
- **Mismatch:** The paper claims specs spanning arithmetic, boolean, list operations, and inductive properties. The current suite is almost entirely Nat‑domain arithmetic/number theory (no list operations). This partially undermines the evaluation coverage claimed.
- **Missing artifacts:** The figures/tables in the paper (fitness progression, niche diversity, violation rates) are not backed by committed result files or plotting scripts.

### 4) Anti‑hack mechanisms
- Rules 1–5 are implemented as described.
- **Empirical-vs-formal ratio:** `EmpiricalScore` is set to the same value as formal success rate in `FitnessEvaluator` → ratio becomes ~1, so the detector cannot trigger even if empirical evaluation were gamed. The paper implies an independent empirical evaluator.
- **Proof reuse:** The threat model mentions certificate reuse; code does not explicitly check for reuse beyond hashes.

### 5) Verified fitness computation
- Paper uses behavioral novelty and complexity in the utility formula.
- Code uses **capability‑novelty** (from capability proofs) for `NoveltyScore`, and a capped complexity penalty on average proof complexity. This is a semantic mismatch with the paper’s behavioral diversity framing.

### 6) Genome representation
- LoopGenome: extra fields (convergence toggles, timeouts) not discussed in paper.
- RulesGenome: includes rule sets (`semantic`, `temporal`, `quantifier`) that do not exist in `internal/rewrite/rules` (only arithmetic is implemented).
- PromptGenome: paper’s SpecTemplate is not present; code uses system/candidate/repair templates and LLM controls.
- StrategyGenome: code adds restart/min‑exploration parameters not described.

### 7) Selection strategies
- Tournament, novelty, MAP‑Elites selectors exist and match the mathematical behavior descriptor in the paper.
- **Missing combined selection** orchestration logic that mixes tournament + novelty weights.

### 8) Implementation size claim
- Paper: ~32k Go LOC across 22 packages.
- Current repo: **28,515 Go LOC** across **26 package dirs** (95 `.go` files). The paper’s claim is ahead of the present codebase.

### 9) Extra components not described
- `internal/egraph` exists but is not referenced in the paper sections reviewed.
- Many generated Lean files in `validation/Validation/Generated/` are untracked artifacts; the paper does not mention generated output management.

## Notes on Recent Additions
- New validators: `internal/synthesis/orchestration_verifier.go`, `internal/evolution/loop_validator.go`.
- New benchmark suite: `benchmarks/specs/*.json`, `benchmarks/suite.go`, `cmd/benchmark`.
- New integration tests: `internal/integration/pipeline_test.go`.

---
Report generated from static inspection; no tests executed.
