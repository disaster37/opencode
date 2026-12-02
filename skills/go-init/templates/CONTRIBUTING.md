# Contributing

## Layout

Dependencies point inward:

```
handler ──▶ service ──▶ domain ◀── repository
```

- `cmd/<app>/` — composition only: load config and wire the graph. No business logic.
- `internal/handler/` — inbound adapters; translate transport input into service calls and render output.
- `internal/service/` — use cases / business rules; orchestrates domain entities and repositories.
- `internal/domain/` — entities, sentinel errors, and the interfaces the domain needs (no framework imports).
- `internal/repository/` — implement the domain's storage interfaces; map storage rows to domain entities.
- `internal/config/` — load all process configuration in one place.

Add `pkg/`, `api/`, `config/`, `migrations/`, `scripts/`, or `tests/` only when a real need appears.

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
