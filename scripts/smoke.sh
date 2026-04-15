#!/usr/bin/env bash
set -euo pipefail

packages=$(
  go list ./benchmarks ./cmd/benchmark ./cmd/validator ./internal/... \
    | grep -Ev 'github.com/neurosymbolic/validator/internal/(integration|llm)$'
)

go test ${packages}
