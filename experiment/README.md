# Experiment: C and Rust Ports

Experimental ports of the neuro-symbolic validator's core algorithms to C and Rust.

## Purpose

- Compare implementation approaches across Go, C, and Rust
- Validate correctness using shared test vectors
- Evaluate performance characteristics

## Structure

```
experiment/
├── test_vectors/   # Shared JSON test data (the contract)
├── rust/           # Rust implementation
└── c/              # C implementation
```

## Test Vectors

All implementations must pass the same test vectors. Test vectors are JSON files
with input/expected output pairs.

## Building

### Rust
```bash
cd rust
cargo build
cargo test
```

### C
```bash
cd c
make
make test
```

## Independence

This experiment is completely independent from the main Go codebase in `internal/`.
No files outside `experiment/` should be modified.
