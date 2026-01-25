# Interfaces (skeleton)

Define contracts between components. The goal is a stable format and clear semantics.

## Planned interfaces

0. **Lean DSL (embedded)**
   - Defines `Spec`, `Candidate`, and proof obligations.
   - See `lean-dsl.md`.

0.1 **IR schema (stub)**
   - Minimal JSON IR for translation.
   - See `ir-schema.md`.
   - Examples: `ir-example.json`, `ir-example-non-auto.json`.

1. **Spec → Internal IR**
   - Input: formal specification
   - Output: typed internal representation

2. **IR → Proof Engine**
   - Input: candidate + specification + context
   - Output: proof / counterexample / undecided

3. **Proof Engine → Artifact Store**
   - Input: proof object and metadata
   - Output: versioned record

4. **Rewrite Engine → Evaluator**
   - Input: transformation candidate
   - Output: metric result + acceptance status

5. **Knowledge Layer ↔ Domain Adapter**
   - Bidirectional interface for queries and proposals.
