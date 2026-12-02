# AGENTS.md

## Before finishing any task

Run the full pipeline and make sure it passes:

```bash
make ci
```

`make ci` runs lint, tests (`-race`), build, and a vulnerability scan through Dagger — the same pipeline CI runs.

## Conventions

- Follow the layout and rules in `CONTRIBUTING.md`.
- Dependencies point inward: `service` → `domain` ← `repository`.
- Expose the stable API from the module root (`package {{.PackageName}}`); keep implementation details in `internal/`.
- Prefer the established library over hand-rolled code.
- Conventional Commits; semantic versioning.
