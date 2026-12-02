# AGENTS.md

## Before finishing any task

Run the full pipeline and make sure it passes:

```bash
make ci
```

`make ci` runs lint, tests (`-race`), build, and a vulnerability scan through Dagger — the same pipeline CI runs.

## Conventions

- Follow the layout and rules in `CONTRIBUTING.md`.
- Prefer the established library over hand-rolled code.
- Keep `cmd/` thin; put logic in `internal/`.
- Dependencies point inward: handler/repository → service → domain.
- Conventional Commits; semantic versioning.
