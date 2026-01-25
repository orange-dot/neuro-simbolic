# Architecture

This document describes the technical architecture for the neuro-symbolic proof-driven self-improvement system.

## Architectural Decisions

### 1. Modular Monolith

**Decision:** Modular monolith for MVP with clear internal boundaries for future decomposition.

**Rationale:**
- Lean 4 CLI interaction is simpler from a single process
- Debugging proof pipeline requires unified state
- MVP priority is functionality, not scalability
- Clear module boundaries allow future microservices extraction

### 2. Orchestrator Language: Go

**Decision:** Go for the orchestrator/validator component.

**Rationale:**
- Performance: compiled, low latency
- Static typing: catches errors at compile time
- Single binary deployment: no dependency management
- Excellent concurrency model with goroutines
- `os/exec` for clean Lean subprocess management
- `context.Context` for native timeout/cancellation
- `encoding/json` for direct IR handling

### 3. Storage Format: JSON Files

**Decision:** JSON files for artifact storage (MVP).

**Rationale:**
- Simple, no external dependencies
- Git-friendly for version control
- Human readable for debugging
- Easy migration path to SQLite if needed

### 4. Candidate Generation: Rule-based (MVP)

**Decision:** Rule-based candidate generation for MVP, no LLM dependency.

**Rationale:**
- Focus on proof loop correctness first
- Deterministic candidates for reproducible testing
- LLM integration as future enhancement

### 5. Lean Integration: CLI Subprocess

**Decision:** Use `lake build` via subprocess for proof checking.

**Rationale:**
- Simple and debuggable
- Existing `lake build` infrastructure works
- Parse JSON diagnostics from Lean output
- Upgrade path: LSP protocol for incremental checking in v2

### 6. Async Model: Task-based with Timeout

**Decision:** Async task queue with configurable timeouts.

**Components with long duration:**
- Lean proof checking: seconds to minutes
- LLM candidate generation: seconds (future)
- Knowledge retrieval: milliseconds

**Design:**
- Goroutines for concurrent proof attempts
- `context.Context` for timeout per task (default 60s for proof)
- Cancellation support for interrupted proof searches

## Module Structure

```
cmd/
  validator/          # CLI entry point
internal/
  ir/                 # IR types, JSON parsing
  lean/               # Lean subprocess runner
  proof/              # Proof coordination
  rewrite/            # Rule-based transformations
  store/              # JSON file storage
  pipeline/           # Orchestration
pkg/
  spec/               # Public spec types (if needed externally)
```

## Interface Design

### 1. CLI → Orchestrator

```
Input:  IR JSON file path
Output: Validation result + artifacts
```

### 2. Orchestrator → Proof Engine

```
Input:  Spec + Candidate (typed IR)
Output: ProofResult { success | failure | timeout }
```

### 3. Proof Engine → Lean

```
Input:  Generated .lean files
Output: lake build exit code + diagnostics
```

### 4. Orchestrator → Knowledge Store

```
Input:  ProofArtifact
Output: ArtifactID
```

### 5. Knowledge Store → Query

```
Input:  Query (by spec, by property, by similarity)
Output: List<Artifact>
```

## Data Flow

```
IR JSON → Parse → Generate Lean → lake build → Parse Result → Store Artifact
             ↓                          ↓
         Validation               ProofResult
```

## Future Upgrade Paths

| Component | MVP | Future |
|-----------|-----|--------|
| Lean integration | CLI subprocess | LSP protocol |
| Storage | JSON files | SQLite + JSON |
| Candidate generation | Rule-based | LLM-assisted |
| Deployment | Single binary | Docker container |
| Parallelism | Goroutines | Distributed workers |
