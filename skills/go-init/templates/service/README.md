# {{.AppName}}

A Go HTTP API with a Nuxt 4 + Nuxt UI single-page app embedded in the binary.

## Quickstart

```bash
# build the UI once so the embedded assets are real (optional for API-only work)
npm --prefix web ci               # or: npm --prefix web install when there is no lockfile
npm --prefix web run build

# run the server (serves the API and the embedded UI)
go run ./cmd/{{.AppName}}
# listening on :8080 (override with APP_ADDR)

# or run the whole pipeline (lint, UI checks, tests, build, vuln) through Dagger
dagger call {{.AppName}} ci
```

> The Dagger path installs the UI with `npm install` (the `nodejs` module has no lockfile detection); the
> `Dockerfile` and local commands prefer `npm ci` when `web/package-lock.json` exists.

Open <http://localhost:8080>.

## Architecture

Dependencies point inward:

```
handler ──▶ service ──▶ domain ◀── repository
```

```
cmd/{{.AppName}}/        composition only: load config, wire the graph
internal/domain/         entities, repository interfaces, sentinel errors
internal/repository/     storage implementations (in-memory by default)
internal/service/        use cases and business rules
internal/handler/        HTTP adapter (net/http)
internal/config/         configuration loading
internal/web/            embeds internal/web/static and serves the SPA
internal/web/static/     generated UI output — do not edit
web/                     Nuxt 4 + Nuxt UI source for the SPA
.dagger/                 Dagger pipeline (lint/test/build/vuln/release)
```

`cmd/{{.AppName}}/main.go` loads `config.Load()`, builds a `net/http` server, and
wires `repository → service → handler`. `handler.HTTP` exposes the API routes and
takes the SPA handler as its fallback, so `internal/handler` never imports
`internal/web`.

## API

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness probe: `{"status":"ok"}`. |
| `GET` | `/api/v1/greetings` | List greetings: `{"greetings":[{"message":"…","created_at":"…"}]}`. |
| `POST` | `/api/v1/greetings` | Create a greeting from `{"name":"Ada"}`; returns `201` with the created greeting. |

Any other `/api/*` path returns a JSON `404` (`{"error":"not found","path":"…"}`).
Everything else is served by the embedded SPA.

## Configuration

| Env var | Default | Description |
| --- | --- | --- |
| `APP_ADDR` | `:8080` | TCP address the server listens on. |
| `APP_GREETING_PREFIX` | `Hello` | Prefix used to build the greeting message. |
| `LOG_LEVEL` | `info` | logrus level (`debug`, `info`, `warn`, `error`). |

## UI development

The SPA is same-origin (`/api/*`) in production. For a fast edit loop run the Go
server and the Nuxt dev server together; `nuxt.config.ts` proxies `/api` to
`http://localhost:8080`:

```bash
# terminal 1 — API
go run ./cmd/{{.AppName}}

# terminal 2 — Nuxt dev server (http://localhost:3000)
npm --prefix web run dev
```

Build the SPA and copy it into the embed directory:

```bash
npm --prefix web run build   # nuxt generate + scripts/copy-to-static.mjs
```

## Embedding

`internal/web/web.go` uses `//go:embed all:static` (not `static/*`): the `all:`
prefix embeds files whose names start with `_` or `.`, which Vite emits for
some chunks. The checked-in `internal/web/static/index.html` is a placeholder so
the module compiles before the first UI build; a real build replaces it.

## Dagger functions

| Command | Description |
| --- | --- |
| `dagger call {{.AppName}} lint` | golangci-lint + `npm run lint`. |
| `dagger call {{.AppName}} frontend-test` | `npm run typecheck` + `npm run test`. |
| `dagger call {{.AppName}} test` | `go test -race -cover ./...`. |
| `dagger call {{.AppName}} build` | Build the UI, then `go build ./...`. |
| `dagger call {{.AppName}} vuln` | Run govulncheck. |
| `dagger call {{.AppName}} ci` | Lint → frontend-test → test → build → vuln. |
| `dagger call {{.AppName}} release` | Build the UI + run GoReleaser (tag-driven). |

## License

{{.License}}
