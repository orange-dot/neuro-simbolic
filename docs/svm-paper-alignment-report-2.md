# SVM Paper ↔ Code Alignment Report 2 (2026-01-27)

## Scope
- Paper: `docs/paper/svm-paper.tex`
- Code: repository as of this run (report-only update; no code or paper edits).
- Focus: architecture, operators, anti-hack mechanisms, genome representation, verification pipeline, benchmarks/evaluation claims.

## Summary
- The adapter chain from Lean orchestration into evolution is present and tested, but a full evolution runner still isn’t wired in a top‑level executable.
- Benchmark suite expanded to **58 specs** (24 easy / 24 medium / 10 hard) with **nat + list + pair** domains. This partially closes the “list operations” gap, but boolean‑domain coverage is still missing.
- Anti‑hack rule 2 now uses a template‑matching empirical signal, but it is still gated by formal success and capped ≤ formal success rate, so the empirical‑vs‑formal ratio cannot exceed the threshold.
- Implementation size diverges from the paper: **30,194 Go LOC** across **28 package dirs** (99 `.go` files).

## Alignment Matrix
Legend: **[aligned]** fully matches, **[partial]** implemented but incomplete/variant, **[missing]** absent, **[diverges]** materially different.

| Paper claim / section | Code artifacts | Status | Notes |
|---|---|---|---|
| Architecture: Evolution → Improvement → Lean verification → Anti‑hack → Archive | `internal/evolution`, `internal/improvement`, `internal/pipeline`, `internal/verify`, `internal/evolution/loop_validator.go`, `internal/synthesis/orchestration_verifier.go` | **[partial→aligned]** | Adapter chain exists; no top‑level evolution runner using it. |
| MAP‑Elites archive & niche buckets | `internal/evolution/archive.go` | **[aligned]** | Buckets match success/complexity/novelty; elite size default 5. |
| Proof‑based fitness + certificates | `internal/evolution/fitness.go`, `internal/verify/certificate.go` | **[partial]** | Structure matches; proof‑reuse detection not explicit; certificate Verify ignores proof hash. |
| Anti‑hack rules (5 mechanisms) | `internal/verify/antihack.go` | **[partial]** | Rule 2 uses template‑matching signal but remains ≤ formal success rate. |
| Selection strategies (tournament, novelty, MAP‑Elites, combined) | `internal/evolution/selection.go` | **[partial]** | Combined/weighted selection orchestration missing; novelty uses EmpiricalScore. |
| Mutation + adaptive rate | `internal/evolution/mutation.go` | **[partial]** | Adaptive formula differs; mutation distributions are coarse vs. paper. |
| Crossover operators (uniform, blend) | `internal/evolution/crossover.go`, `internal/genome/*` | **[aligned]** | Uniform + blend behavior matches description. |
| Genome representation (Loop/Rules/Prompt/Strategy) | `internal/genome/*.go` | **[partial]** | Field sets/ranges differ; SpecTemplate missing; rule sets reference non‑existent modules. |
| Knowledge reuse / similarity | `internal/knowledge`, `internal/cache`, `internal/improvement` | **[partial]** | Graph + similarity cache exist; not wired into LoopValidator default factory. |
| Proof transfer (future work in paper) | `internal/transfer/*` | **[partial]** | Transfer engine exists but not integrated into pipeline or improvement loop. |
| Benchmark suite (50 specs) | `benchmarks/specs/*.json`, `benchmarks/suite.go`, `cmd/benchmark` | **[partial→aligned]** | 58 specs now; domains nat+list+pair. |
| Implementation size (~32k LoC, 22 packages) | repo‑wide Go counts | **[diverges]** | Current: 30,194 Go LOC, 28 package dirs, 99 `.go` files. |
| Evaluation results (figures/tables) | `experiment/`, `benchmarks/` | **[partial]** | Suite runner exists; no committed result files or plotting scripts for paper figures. |

## Detailed Findings

### 1) Architecture wiring
- Adapter chain exists and is exercised by integration tests:
  - `pipeline.Orchestrator` → `synthesis.OrchestrationVerifier` → `evolution.LoopValidator` → `evolution.FitnessEvaluator`.
- **Gap:** No top‑level executable wires the full evolutionary loop to these adapters. Only `cmd/validator` (single IR) and `cmd/benchmark` (suite) are available.

### 2) Anti‑hack empirical signal
- `FitnessEvaluator` now computes `EmpiricalScore` from template‑matching confidence (`internal/sketch` registry) instead of copying formal success.
- However, **empirical confidence is only accumulated for successful formal proofs** and each per‑spec contribution is ≤1.0, so empirical score cannot exceed formal success rate.
- Result: **Rule 2 (empirical/formal ratio > threshold)** still cannot trigger in practice.

### 3) Novelty semantics mismatch
- `VerifiedFitness` introduces `ProofNoveltyScore` and `BehavioralNoveltyScore` fields, but only proof‑novelty is computed.
- `NoveltySelection` uses `EmpiricalScore` in the behavior descriptor (to avoid circularity), diverging from the paper’s behavior‑based novelty definition.

### 4) Benchmark suite coverage
- **Count:** 58 specs total (24 easy / 24 medium / 10 hard).
- **Domains:** `nat` (50), `list` (5), `pair` (3).
- **Mismatch:** Paper claims boolean/list/inductive coverage; list is partially present now, but boolean domain is still absent.

### 5) Genome representation
- LoopGenome adds convergence + timeout toggles not in paper.
- RulesGenome includes rule sets (`semantic`, `temporal`, `quantifier`) without implementations under `internal/rewrite/rules` (only arithmetic rules exist).
- PromptGenome omits `SpecTemplate` and uses system/candidate/repair templates with TopP, CoT, NumCandidates.
- StrategyGenome includes restart/min‑exploration parameters not described.

### 6) Selection strategies
- Tournament, novelty, MAP‑Elites selectors exist and match the paper’s descriptor, except novelty uses EmpiricalScore.
- **Missing combined selection orchestration** that mixes tournament + novelty weights.

### 7) Evaluation artifacts
- `cmd/benchmark` can run specs and save results, but no committed result files or plotting scripts corresponding to paper figures/tables were found.

### 8) Extra components not described in paper
- `internal/category`, `internal/diagnostic`, `internal/sketch`, `internal/tactics`, `internal/transfer`, `internal/egraph` exist but aren’t referenced in the paper sections reviewed.

## Notes on Observed Additions
- Template‑matching registry for empirical scoring: `internal/sketch/*`.
- Expanded benchmark suite with list/pair domains: `benchmarks/specs/*.json`.
- Behavior descriptor in novelty selection uses empirical score: `internal/evolution/selection.go`.

---
Report generated from static inspection; no tests executed.
