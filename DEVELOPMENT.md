# Development

Use this file as the implementation entrypoint for local work.

## Tooling

- Go `1.25.x`
- Lean 4 / `lake` for the proof layer

## Canonical Smoke Path

```bash
bash scripts/smoke.sh
```

This is the shortest trustworthy proof path for the repo today. It exercises
the core Go packages and excludes environment-heavy packages that require extra
network, socket, or Lean setup.

## Optional Proof Path

```bash
cd validation
lake build
```

Use this when you want to validate the Lean layer directly.

## Repo Hygiene

- root-level binaries and generated build noise should not live in the public root
- generated paper outputs belong under `docs/generated/`
- source paper material belongs under `docs/paper/`
