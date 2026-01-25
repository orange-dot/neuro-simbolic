# Technical Risk Registry

This document catalogs technical risks for the neuro-symbolic proof-driven self-improvement system.

## Risk Matrix

| ID | Risk | Probability | Impact | Priority |
|----|------|-------------|--------|----------|
| R1 | Lean performance bottleneck | High | High | Critical |
| R2 | Lean toolchain instability | Medium | Medium | High |
| R3 | IR translation bugs | High | High | Critical |
| R4 | Resource exhaustion | Medium | High | High |
| R5 | State corruption | Medium | High | High |
| R6 | LLM integration failure | Medium | Medium | Medium |
| R7 | Cross-platform issues | Medium | Low | Low |

---

## R1: Lean Performance Bottleneck

**Risk:** Proof checking too slow for iterative development.

**Probability:** High
**Impact:** High

**Mitigations:**
1. Incremental builds (`lake build` already caches)
2. Proof caching by content hash
3. Parallel proof attempts for independent candidates
4. Early termination for obviously invalid candidates

**Detection:**
- Benchmark: 100 proof attempts, track p50/p99 latency
- Alert if p99 > 30s

**Owner:** Core team

---

## R2: Lean Toolchain Instability

**Risk:** Lean 4 / mathlib breaking changes disrupt development.

**Probability:** Medium
**Impact:** Medium

**Mitigations:**
1. Pin `lean-toolchain` version
2. Isolation layer between IR and Lean codegen
3. Minimal mathlib dependencies
4. CI test suite for regression detection

**Detection:**
- Weekly upstream check
- Automated build on toolchain update

**Owner:** Core team

---

## R3: IR Translation Bugs

**Risk:** IR → Lean translation generates invalid code.

**Probability:** High (during development)
**Impact:** High

**Mitigations:**
1. Round-trip testing: IR → Lean → parse → compare
2. Golden file tests for known examples
3. Lean type-check as immediate validation
4. Structured error messages with IR context

**Detection:**
- Every build
- Pre-commit hook validation
- CI test suite

**Owner:** IR/Lean integration team

---

## R4: Resource Exhaustion

**Risk:** Proof search consumes all memory/CPU.

**Probability:** Medium
**Impact:** High

**Mitigations:**
1. Per-process memory limit (via job runner or OS limits)
2. Hard timeout for every proof attempt (default: 60s)
3. Queue depth limit
4. Graceful degradation (skip, don't crash)

**Detection:**
- Resource monitoring
- Alerting on threshold breach
- OOM killer logs

**Owner:** Infrastructure team

---

## R5: State Corruption

**Risk:** Inconsistent state between artifacts and knowledge base.

**Probability:** Medium
**Impact:** High

**Mitigations:**
1. Atomic writes (write to temp, then rename)
2. Content-addressable storage (hash-based IDs)
3. Validation on read
4. Rebuild index from artifacts if corrupted

**Detection:**
- Integrity check on startup
- Periodic consistency validation
- Hash verification on load

**Owner:** Storage team

---

## R6: LLM Integration Failure

**Risk:** LLM API unavailable or rate-limited.

**Probability:** Medium
**Impact:** Medium (MVP works without LLM)

**Mitigations:**
1. Fallback to rule-based candidate generation
2. Local model option (Ollama)
3. Request retry with exponential backoff
4. Cache LLM responses

**Detection:**
- Health check endpoint
- Circuit breaker pattern
- Error rate monitoring

**Owner:** LLM integration team

---

## R7: Cross-Platform Issues

**Risk:** Scripts/paths don't work on Linux/Mac.

**Probability:** Medium
**Impact:** Low (Windows-first for MVP)

**Mitigations:**
1. Path normalization utilities
2. Docker container for reproducible environment
3. CI on multiple platforms

**Detection:**
- GitHub Actions matrix build (Windows, Linux, macOS)
- Community testing

**Owner:** DevOps team

---

## Verification Checklist

How to verify risk mitigations are working:

- [ ] End-to-end flow: IR → Lean → proof → artifact stored
- [ ] Timeout behavior: Hanging proof gets killed properly
- [ ] Error propagation: Invalid IR gives clear error message
- [ ] State recovery: Kill mid-process, restart, no corruption
- [ ] Resource limits: Proof attempt respects memory/time limits

## Review Schedule

- Weekly: Review active mitigations
- Monthly: Update probability/impact assessments
- Quarterly: Full risk registry review
