# Dagger Pipeline

Every step of the build — locally via `make` and in CI via GitHub Actions — calls the **same** Dagger functions. There
is exactly one implementation of lint/test/build/vuln/release, and it runs in containers, so results are reproducible
across machines.

## Documented flow / version

This reference documents the **current Dagger CLI workspace flow** (`dagger.toml` + `dagger module init`), as shipped
by Dagger CLI **v1.0.0-beta.30** and the current Go SDK docs (`docs/current_docs/reference/sdks/go.mdx`).

- Config file: **`dagger.toml`** (workspace config). Modules live under `.dagger/modules/<name>/` and are registered in
  `dagger.toml` under `[modules.<name>]`.
- Module init: **`dagger module init go --name <name>`** (after `dagger module install dagger.io/sdk/go`). This is the
  current command; `dagger develop` is the legacy flow and is not used here.
- Call: **`dagger call <module-name> <function>`** (e.g. `dagger call my-app ci`). `dagger api call <module-name> <function>` is the
  explicit GraphQL form; the shorthand `dagger call` is what the Makefile and CI use. The `<module-name>` is the app
  name (`{{.AppName}}`), the same value passed to `dagger module init go --name`.

If your installed Dagger CLI differs, run `dagger module init --help` and `dagger call --help` and adjust the commands
accordingly — the module source below is SDK-version-stable.

## Module design

The module is a normal Go `main` package. Its constructor accepts the project source; exported methods are the
functions the CLI exposes (method names are kebab-cased on the CLI: `Lint` → `lint`).

```go
package main

import (
	"context"

	"dagger/<app>/internal/dagger"
)

type <DaggerModuleName> struct {
	Source *dagger.Directory
}

func New(
	// The project source, auto-populated by Dagger.
	ws *dagger.Workspace,
) *<DaggerModuleName> {
	return &<DaggerModuleName>{Source: ws.Directory("/")}
}
```

Functions:

| Function | Purpose |
| --- | --- |
| `Lint` | `golangci-lint run` in a `golang:<ver>` container. |
| `Test` | `go test -race -cover ./...`. |
| `Build` | `CGO_ENABLED=0 go build -trimpath ./...`. |
| `Vuln` | `govulncheck ./...`. |
| `Release` | `goreleaser release` inside a container (tag-driven; needs a GitHub token). |
| `Ci` | Aggregate: **Lint → Test → Build → Vuln** (does **not** include `Release`). |

`Release` is deliberately excluded from `Ci`: it is tag-driven and needs git history plus a GitHub token, so it only
runs from the release workflow.

## Container primitives

```go
base := dag.Container().
	From("golang:" + goVersion).
	WithDirectory("/src", m.Source).
	WithWorkdir("/src").
	WithMountedCache("/go/pkg/mod", dag.CacheVolume("gomod"))
```

- `dag.Container().From("golang:<ver>")` — the toolchain image.
- `.WithDirectory("/src", m.Source)` — mount the project source (lazy; nothing is uploaded until used).
- `.WithWorkdir("/src")` — run commands from the source root.
- `.WithExec([]string{"go", "test", "-race", "./..."})` — run a command; chain `.Sync(ctx)` to force execution.
- `.WithMountedCache("/go/pkg/mod", dag.CacheVolume("gomod"))` — persist the Go module cache across runs.

`Lint` uses the official `golangci/golangci-lint` image; `Vuln` installs `govulncheck` via `go install`; `Release` uses
the `goreleaser/goreleaser` image with the source and a cache volume for the Go module cache.

## Why one pipeline

Because `make lint` and `ci.yml` both run `dagger call <name> lint`, a green local run means a green CI run. There is no
second, drifting definition of "the build".
