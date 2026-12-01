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

## Pull requests

- Keep changes focused; one logical change per PR.
- Describe the change and include a test plan.
- Ensure `make ci` passes and the PR template checklist is complete.
