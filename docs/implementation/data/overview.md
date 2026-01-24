# Data (formats and flows)

This document defines data types and flows between layers.

## Core types

- **Spec**: formal problem specification (invariants, goal, transitions, metric).
- **Candidate**: proposed transformation or solution.
- **Proof**: proof or counterexample.
- **ProofArtifact**: bundle of Lean proof files and metadata.
- **Artifact**: versioned package (spec + proof + metadata).
- **MetricReport**: metric report before/after.

## Flows

1. Spec -> Generator -> Candidates
2. Candidates + Spec -> Proof Engine
3. Proof -> ProofArtifact -> Artifact Store
4. Artifact -> Knowledge Layer
5. Knowledge -> Rewrite Engine
