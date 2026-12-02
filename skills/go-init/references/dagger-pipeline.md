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

The operator module declares its embedded dependency against **engine v0.21.8**. Dagger 1.0 supports mixed engine
versions, but a live `dagger call` is the definitive check that the pinned dependency resolves.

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

## Service / webapp module

The service archetype overwrites the module with `templates/dagger/service/main.go`. It adds a Node side to the normal
Go pipeline and always builds the UI **before** any Go build that embeds it:

| Function | Purpose |
| --- | --- |
| `Lint` | `golangci-lint run` on the source, then `npm run lint` (ESLint) on `web/`. |
| `FrontendTest` | `npm run typecheck` then `npm run test` (Vitest) in the Node container. |
| `Test` | `go test -race -cover ./...` against the raw source (the checked-in placeholder satisfies the embed). |
| `Build` | Runs the UI build, grafts `internal/web/static` into the source via `sourceWithUI()`, then `go build ./...`. |
| `Vuln` | `govulncheck ./...`. |
| `Ci` | `lint → frontend-test → test → build → vuln` (fail-fast). |
| `Release` | Node 22 + Go + GoReleaser; runs the tag-driven release inside Dagger. |

**UI build order:** `web/` → `nuxt generate` → `web/.output/public` → `scripts/copy-to-static.mjs` →
`internal/web/static` → `//go:embed all:static`. `sourceWithUI()` mounts the copied assets back onto the source so the
Go build embeds the real SPA; `Test` deliberately runs against the *raw* source so Go tests pass without Node (the
placeholder `index.html` satisfies the embed directive).

**npm cache:** `uiBase()` mounts `dag.CacheVolume("npm")` at `/src/web/node_modules` and installs with `npm ci` when
`web/package-lock.json` exists, falling back to `npm install` otherwise.

**Placeholder:** `internal/web/static/index.html` ships in the template so `go build ./...` and `go test` compile before
the first UI build. The `Build` step replaces it inside the container only.

**GoReleaser history caveat:** `Release` needs the full git history (tags) and a clean checkout, so it must run against
a real clone with `.git/` present, on a tag. The goreleaser `before` hooks build the UI themselves in the release
container, so that container carries Node, Go, git, and ca-certificates.

## Operator module

The operator archetype overwrites the module with `templates/dagger/operator/main.go` and merges
`templates/dagger/operator/dagger-module.toml` into `.dagger/modules/<app>/dagger-module.toml`. The module embeds
`*dagger.OperatorSDK` from `github.com/disaster37/dagger-library-go/operator-sdk@3.0.0`:

```toml
[[dependencies]]
name = "operator-sdk"
source = "github.com/disaster37/dagger-library-go/operator-sdk@3.0.0"
```

The constructor takes the source explicitly: `New(src *dagger.Directory)`. Because `src` is a **constructor** argument,
`--src .` goes **before** the function path, not after it:

```bash
dagger call <app> --src . get-cli export --path ./bin
dagger call <app> --src . test
dagger call <app> --src . ci --version 0.0.0
dagger call <app> --src . release --version "${GITHUB_REF_NAME}" \
  --registry-username env:REGISTRY_USERNAME --registry-password env:REGISTRY_PASSWORD
```

Flag placement can vary slightly by Dagger CLI version; verify with `dagger call --help`.

| Function | Purpose |
| --- | --- |
| `GetCli` | Export the pinned `operator-sdk`/`controller-gen`/`kustomize`/`opm` CLIs. |
| `Test` | envtest with `WithKubeversion`. |
| `CI` | `Release` with `WithPublish: false` — generate, format, lint, vuln, envtest, build. |
| `Release` | `Release` with `WithPublish: true` — publish operator, bundle and catalog images. |

**Pins:** `sdkVersion v1.39.2`, `kubeVersion 1.36.0`, `controllerGenVersion v0.18.0`,
`kustomizeVersion v5.4.3`, `cleanCrdVersion v0.1.9`, `opmVersion v1.48.0`.

There is **no Makefile**: every generate/format/lint/test/release step routes through this module. The generated
binding signatures (return types on `New`, `SDK().GetCli()`, `Golang().Test`, `OperatorSDK.Release`) were verified from
the dependency module source; `dagger generate` is the canonical confirmation for your CLI/engine combination. The
default `CI` does not run OLM e2e (it needs a real cluster); add a dedicated job if required.
