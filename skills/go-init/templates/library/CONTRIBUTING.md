# Contributing

## Commits

Follow [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `refactor:`, `test:`,
`chore:`, `build:`, `ci:`.

## Before you open a PR

Run the full pipeline locally:

```bash
make ci
```

This is the same pipeline CI runs, so a green local run means a green CI run.

## Layout

Dependencies point inward:

```text
service ──▶ domain ◀── repository
```

- `internal/domain` — entities, sentinel errors, and the interfaces the domain needs; no framework imports.
- `internal/service` — use cases; depends on domain interfaces only.
- `internal/repository` — implements the domain's storage interfaces.
- The module root (`package {{.PackageName}}`) is the stable public API; keep implementation details in `internal/`.

## Pull requests

- Keep changes focused; one logical change per PR.
- Describe the change and include a test plan.
- Ensure `make ci` passes and the PR template checklist is complete.
