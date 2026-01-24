# Architecture Brief (Draft)

This document turns the initial concept into an actionable architecture frame. It is non-implementation and intended to guide design choices, research direction, and system boundaries.

Primary concept reference:
- `docs/init/mathematical-machine-intelligence-framework.md`

## 1) Problem statement

Current AI systems are largely probabilistic and opaque. This project explores a mathematical, proof-driven alternative where systems can only self-improve through verifiable transformations and produce behavior with formal guarantees.

## 2) Vision

Build a neuro-symbolic intelligence framework grounded in formal math (proof theory, computability, category theory, algebraic structures) that:
- Represents knowledge in compositional, verifiable structures.
- Generates synthetic theorems as specifications and test cases.
- Evolves only via provably safe transformations.
- Targets critical domains where guarantees matter.

## 3) Scope

In scope (v1 research):
- Formalization of key concepts and terminology.
- A minimal proof-driven self-improvement loop (toy scale).
- A synthetic theorem generator and a proof checker integration.
- One demonstrative domain (robotics, software synthesis, or math reasoning).

Out of scope (v1):
- Large-scale production deployment.
- Open-ended AGI claims without formal metrics.
- Heavy neural pipelines beyond basic perception modules.

## 4) Guiding principles

- Proofs over heuristics: changes must be provably correct.
- Compositionality: verified parts compose into verified wholes.
- Transparency: reasoning traces are first-class artifacts.
- Minimal assumptions: avoid biological metaphors unless essential.

## 5) Core components (conceptual)

1. Synthetic Data / Theorem Generator
   - Produces formal specifications and edge cases.

2. Proof Engine Layer
   - Proof assistant or ATP (Lean/Coq/SMT/custom).
   - Verifies candidate transformations and outputs.

3. Knowledge Representation
   - Algebraic or graph-based structures with typed semantics.

4. Self-Improving Core
   - Proposes modifications, accepts only proof-validated ones.

5. Application Layer
   - Domain adapters for robotics control, software synthesis, or math reasoning.

## 6) Data and knowledge flows

- Specs and constraints are generated or authored.
- Candidate solutions are constructed by the core.
- Proof engine validates solutions or suggests repairs.
- Verified artifacts are stored as reusable knowledge objects.

## 7) Non-functional requirements (targets)

- Correctness: formal guarantees where possible.
- Reproducibility: deterministic proof chains and versioned artifacts.
- Auditability: traceable reasoning and proof metadata.
- Scalability (research): modular, composable components.

## 8) Research track (near-term)

- Define a "provable improvement metric".
- Identify minimal formal language for specs and proofs.
- Build a proof-aware rewrite loop (toy domain).
- Compare against baselines in a small benchmark.

## 9) Risks and open questions

- Proof search may be too slow for practical use.
- Godel limits constrain self-referential guarantees.
- Selecting the right abstraction level for knowledge representation.
- Choosing a first domain that is both tractable and illustrative.

## 10) Milestones (draft)

M1: Precise definitions and core invariants.  
M2: Proof-driven loop in a toy domain.  
M3: Demonstration in one applied domain.  
M4: Paper or technical report with results and limitations.
