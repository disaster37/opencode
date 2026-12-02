# AGENTS.md

## Before finishing any task

Run the full pipeline and make sure it passes:

```bash
make ci
# or: dagger call {{.AppName}} ci
```

`make ci` runs lint (Go + ESLint), frontend typecheck + tests, Go tests (`-race`), build, and a vulnerability scan
through Dagger — the same pipeline CI runs.

## Conventions

- Follow the layout and rules in `CONTRIBUTING.md`.
- Keep `cmd/` thin; put logic in `internal/`.
- Dependencies point inward: handler/repository → service → domain.
- `internal/web/static/` is **generated** by `npm --prefix web run build`; never edit it by hand.
- The UI uses Nuxt 4 + Nuxt UI v4: `UApp` at the root, `UCard`, `UButton`, `UFormField`, `UInput`, `UTable`, `UAlert`.
  `UModal` is controlled with `v-model:open`.
- Keep `ui.fonts: false` and `app.buildAssetsDir: '/assets/'` in `nuxt.config.ts`.
- Conventional Commits; semantic versioning.

## Common commands

```bash
npm --prefix web run build   # generate the SPA into internal/web/static
go run ./cmd/{{.AppName}}    # run the API + embedded UI on :8080
dagger call {{.AppName}} ci  # full pipeline
```
