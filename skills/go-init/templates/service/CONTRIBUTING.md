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
- `internal/repository/` — implement the domain's storage interfaces.
- `internal/web/` — embed `internal/web/static` and serve it with SPA fallback. `internal/web/static/` is **generated**; never edit it by hand.
- `internal/config/` — load all process configuration in one place.
- `web/` — Nuxt 4 + Nuxt UI source for the SPA.

## UI rules

- Nuxt 4 + Nuxt UI v4, client-only (`ssr: false`), generated with `nuxt generate`.
- `app.buildAssetsDir` stays `/assets/`; `ui.fonts: false`; keep `UApp` as the root of `app.vue`.
- Use Nuxt UI v4 components (`UApp`, `UCard`, `UButton`, `UFormField`, `UInput`, `UTable`, `UAlert`). `UModal` is controlled with `v-model:open`.
- After changing the UI, run `npm --prefix web run build` so the new assets land in `internal/web/static`.

## Commits

Follow [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `refactor:`, `test:`,
`chore:`, `build:`, `ci:`.

## Tests

```bash
npm --prefix web run typecheck
npm --prefix web run test
go test -race ./...
```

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
