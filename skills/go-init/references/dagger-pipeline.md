# Dagger Pipeline

Every step of the build — locally via `make` and in CI via GitHub Actions — calls the **same** Dagger functions. There
is exactly one implementation of lint/test/build/vuln/release, and it runs in containers, so results are reproducible
across machines.

## Dagger module selection policy

Before writing container logic, choose a module in this order and **record the decision in a comment**:

1. **Prefer `github.com/disaster37/dagger-library-go` modules first** (`golang@v0.0.24`, `operator-sdk@2.0.20`,
   `image`, `git-module`, `codecov`, `helm`). Pin the **published tags**; the `3.0.0`/v3 refs are not tags.
2. **Then search `https://daggerverse.dev/search`** for the best existing module.
3. **Only then implement a local function**, documenting why no existing module fit.

The local modules below are therefore **thin composition layers** over these libraries.

### Module map

| Module | Source | Used for | Why |
| --- | --- | --- | --- |
| golang | `github.com/disaster37/dagger-library-go/golang@v0.0.24` | Go toolchain image, golangci-lint, govulncheck, gofumpt, private-module support, build | First-party library; resolves the toolchain from `go.mod` and provides caching + private modules. |
| nodejs | `github.com/Dudesons/daggerverse/nodejs@v0.8.0` | Nuxt `install`/`lint`/`test`/`run build:nuxt`, `.output/public` export | Best daggerverse module for Node pipelines; exposes exactly the functions the UI build needs. |
| operator-sdk | `github.com/disaster37/dagger-library-go/operator-sdk@2.0.20` | operator-sdk/controller-gen/kustomize/opm CLIs, envtest, OLM release | First-party library; pins the operator toolchain. |
| (local) GoReleaser wrapper | `goreleaser/goreleaser` image | tag-driven release with `GITHUB_TOKEN` | **Gap:** `github.com/goreleaser/goreleaser@v2.10.2` exists but its `run(context, args)` has no secret/token input, so a thin local wrapper injects the token as a Dagger secret. |

> **`node` vs `nodejs`:** `github.com/Dudesons/daggerverse/node@v0.7.0` was the first choice, but its root object is
> named `Node`, which collides with the core `Node` type. `dagger module client add` silently emits only
> `dagger.gen.go` with **no callable bindings**, so `dag.Node(...)`/`dag.WithSource(...)` do not exist. The same
> author's `nodejs@v0.8.0` has the identical API under the object name `Nodejs` and generates full Go bindings.

## Documented flow / version

This reference documents the **current Dagger CLI workspace flow** (`dagger.toml` + `dagger module init`), verified
against Dagger CLI **v1.0.0-beta.30** with the Go SDK it installs (`dagger.io/sdk/go`, resolved to
`github.com/dagger/go-sdk v1.10.0`).

- Config file: **`dagger.toml`** (workspace config). Modules live under `.dagger/modules/<name>/` and are registered in
  `dagger.toml` under `[modules.<name>]`.
- Module init: **`dagger module install dagger.io/sdk/go`** (once per workspace) then
  **`dagger module init go --name <name> -y`**. The install step also creates `dagger.toml` when it is absent. Running
  `dagger module init` in a workspace that has **not** installed the SDK fails with **`NO AVAILABLE SDKs`** — that is
  the symptom to look for if the flow "does not work". `dagger module init --help` prints the same message because no
  SDK scope exists yet. There is no `dagger sdk install go` command; `dagger sdk` only has `list` and `scope`.
- Module source: the Go SDK generates the module as `package <pkg>` (the module name with `-` → `_`), **not**
  `package main`. `dagger compile ./...`-style errors such as
  `import "dagger/<app>" is a program, not an importable package` mean the module source was left as `package main`.
- Call: **`dagger call <module-name> <function>`** (e.g. `dagger call my-app ci`). The `<module-name>` is the app
  name (`{{.AppName}}`), the same value passed to `dagger module init go --name`.

If your installed Dagger CLI differs, run `dagger module init --help`, `dagger module client --help`, and
`dagger call --help` and adjust accordingly — the module source below is written against the v1 Go SDK.

The operator module declares its embedded dependency against **engine v0.21.8**. Dagger 1.0 supports mixed engine
versions, but a live `dagger call` is the definitive check that the pinned dependency resolves.

## Module design

The module is a normal Go package. Its constructor accepts the project source; exported methods are the functions the
CLI exposes (method names are kebab-cased on the CLI: `Lint` → `lint`). The package name is the module name with
non-identifier characters replaced by `_` (e.g. `my-app` → `package my_app`).

```go
package <pkg>

import (
	"dagger.io/dagger/core"
)

type <DaggerModuleName> struct {
	// +private
	Source *core.Directory
}

func New(
	// The project source, auto-populated by Dagger.
	ws *core.Workspace,
) *<DaggerModuleName> {
	return &<DaggerModuleName>{Source: ws.Directory("/")}
}
```

The core API is imported directly from `dagger.io/dagger/core` (`core.NewContainer()`, `core.NewCacheVolume()`,
`core.NewSecret()`, …). The `dag` global resolves for the library clients because the scope sets
`globalClient = true`. The SDK also generates `dagger.gen.go`, `cmd/<app>-dispatch/`, `internal/dagger/entrypoint/`
(a `.dang` entrypoint), and `internal/dagger/clients/<client>/`; these are generated artifacts and must be committed.

Functions (CLI/library/service without UI):

| Function | Purpose |
| --- | --- |
| `Lint` | Delegates to `Golang.Lint` (golangci-lint). |
| `Test` | `go test -race -cover ./...` on `Golang.Container()` (the library's `Test` does not enable `-race`). |
| `Build` | `CGO_ENABLED=0 go build -trimpath ./...` on `Golang.Container()`. |
| `Vuln` | Delegates to `Golang.Vulncheck`. |
| `Release` | Thin token-aware GoReleaser wrapper (tag-driven; needs a GitHub token). |
| `Ci` | Aggregate: **Lint → Test → Build → Vuln** (does **not** include `Release`). |

`Release` is deliberately excluded from `Ci`: it is tag-driven and needs git history plus a GitHub token, so it only
runs from the release workflow.

## Container primitives

The module does not hand-roll a Go image. It composes the `golang` client:

```go
func (m *<DaggerModuleName>) golang() *golangclient.Golang {
	return dag.Golang(m.Source)
}

// race wrapper — the library's Test does not pass -race
m.golang().Container().
	WithExec([]string{"go", "test", "-race", "-cover", "./..."}).
	Stdout(ctx)

// build
m.golang().Container().
	WithEnvVariable("CGO_ENABLED", "0").
	WithExec([]string{"go", "build", "-trimpath", "./..."}).
	Stdout(ctx)
```

`dag.Golang(src *core.Directory, opts ...golangclient.GolangOpts) *Golang` resolves the toolchain from `go.mod` and
returns an object whose `Container()` (an exposed field) already mounts the source at `/src`, the module cache, the
build cache, and any private-module configuration. The v0.0.24 surface is:

- `Container() *core.Container` — the configured toolchain container (workdir `/src`).
- `Lint(ctx, opts ...GolangLintOpts) (string, error)` — golangci-lint.
- `Vulncheck(ctx) (string, error)` — govulncheck.
- `Build(opts ...GolangBuildOpts) *core.Directory`.
- `Test(ctx, opts ...GolangTestOpts) (string, error)` — **returns a `string`, not a `*File`** (it runs `go test` and
  returns stdout).
- `Format() *core.Directory`.
- `Bench`, `ModVersion`, `WithPrivate`, `WithPrivateLoad` — not used by the scaffold.

There is **no `Ci` and no `WithSource`** in v0.0.24 (those existed only on the unpublished v3 branch). The scaffold's
`Ci` is composed locally, and the service re-binds the source by mounting it over the container's `/src` workdir.


## Why one pipeline

Because `make lint` and `ci.yml` both run `dagger call <name> lint`, a green local run means a green CI run. There is no
second, drifting definition of "the build".

## Service / webapp module

The service archetype overwrites the module with `templates/dagger/service/main.go`, composing the `golang` and
`nodejs` clients. It always builds the UI **before** any Go build that embeds it:

```go
func (m *<DaggerModuleName>) ui() *nodejsclient.Nodejs {
	return dag.Nodejs().
		WithVersion("22").                                                        // sets the base container; must be first
		WithSource(m.Source.Directory("web"), nodejsclient.NodejsWithSourceOpts{Persisted: true}).
		WithNpm().
		Install()
}

func (m *<DaggerModuleName>) uiBuild() *core.Directory {
	return m.ui().
		Run([]string{"build:nuxt"}, false).                                        // `npm run build:nuxt` = nuxt generate
		Directory(nodejsclient.NodejsDirectoryOpts{Path: ".output/public"})
}

func (m *<DaggerModuleName>) sourceWithUI() *core.Directory {
	return m.Source.WithDirectory("internal/web/static", m.uiBuild())
}
```

| Function | Purpose |
| --- | --- |
| `Lint` | `Golang.Lint` then `ui().Lint().Do(ctx)` (ESLint). |
| `FrontendTest` | `ui().Run(["typecheck"]).Test().Do(ctx)` (typecheck + Vitest). |
| `Test` | `go test -race -cover ./...` on `Golang.Container()` against the raw source (the checked-in placeholder satisfies the embed). |
| `Build` | `Golang.Container().WithDirectory("/src", sourceWithUI())` then `CGO_ENABLED=0 go build -trimpath ./...` (v0.0.24 has no `WithSource`). |
| `Vuln` | `Golang.Vulncheck`. |
| `Ci` | `lint → frontend-test → test → build → vuln` (fail-fast). |
| `Release` | `sourceWithUI()` then GoReleaser in the official image with `GITHUB_TOKEN` as a secret (Go-only container). |

**UI build order:** `web/` → `nuxt generate` (`build:nuxt`) → `web/.output/public` → injected into
`internal/web/static` by `sourceWithUI()` → `//go:embed all:static`. The local module injects the output directly (no
`scripts/copy-to-static.mjs`); the `Dudesons/nodejs` module persists the source so the build output can be read back
with `Directory({Path: ".output/public"})`. `Test` deliberately runs against the *raw* source so Go tests pass without
Node (the placeholder `index.html` satisfies the embed directive).

**`WithVersion` first:** `dag.Nodejs()` returns an unconfigured object; `WithVersion` sets the base container
(`node:<version>-alpine`) and `WithSource`/`WithNpm`/`Install` all dereference it. The generated call order is
**`WithVersion("22")` → `WithSource(src, NodejsWithSourceOpts{Persisted: true})` → `WithNpm()` → `Install()`**;
`WithNpm()` must precede `Install()` because `Install()` runs `<PkgMgr> install` and `WithNpm()` sets `PkgMgr` to
`npm`.

**npm cache:** `WithNpm()` mounts the npm cache volume (`/root/.npm`) and `Install()` then runs `npm install`. The
nodejs module has no lockfile detection — it always runs `<PkgMgr> install` with `PkgMgr=npm`. The `npm ci` /
`npm install` lockfile fallback lives only in the `Dockerfile` (the non-Dagger path).

**Placeholder:** `internal/web/static/index.html` ships in the template so `go build ./...` and `go test` compile before
the first UI build. The `Build` step replaces it inside the container only.

**GoReleaser token gap:** the daggerverse module `github.com/goreleaser/goreleaser@v2.10.2` exists, but its
`run(context, args)` takes no secret/token input, so it cannot inject `GITHUB_TOKEN` securely. `Release` is therefore a
thin local wrapper that runs `goreleaser release` in the official image with `GITHUB_TOKEN` mounted as a Dagger secret.
Because `sourceWithUI()` injects the UI first, this container is Go-only (no Node) and `.goreleaser.yml` has no npm
before-hooks.

**GoReleaser history caveat:** `Release` needs the full git history (tags) and a clean checkout, so it must run against
a real clone with `.git/` present, on a tag.**

## Operator module

The operator archetype overwrites the module with `templates/dagger/operator/main.go`. The pinned
`operator-sdk` module (`github.com/disaster37/dagger-library-go/operator-sdk@2.0.20`) is added as a **module client**,
not via a `dagger-module.toml` overlay — `dagger generate` owns `[[dependencies]]` and replaces manual edits:

```bash
dagger module client add github.com/disaster37/dagger-library-go/operator-sdk@2.0.20 --sdk=go -y
```

This records the client in `dagger.toml` under `[sdks.go.scopes.".dagger/modules/<app>"]` and pins it in `dagger.lock`.
The generated client package is `dagger/<app>/internal/dagger/clients/operator-sdk` (package name `operatorsdk`). To use
`dag.OperatorSDK(...)`, the scope must also set:

```toml
[sdks.go.scopes.".dagger/modules/<app>".settings]
globalClient = true
```

With that, the module builds the sdk object and calls it:

```go
func (m *<DaggerModuleName>) operator() *operatorsdk.OperatorSDK {
	return dag.OperatorSDK(
		m.Src.WithoutDirectory(".dagger"),
		projectName,
		operatorsdk.OperatorSDKOpts{SDKVersion: sdkVersion, OpmVersion: opmVersion, /* … */},
	)
}
```

The constructor takes the source explicitly: `New(src *core.Directory)`. Because `src` is a **constructor** argument,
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
| `GetCli` | Export the pinned `operator-sdk`/`controller-gen`/`kustomize`/`opm` CLIs (calls `SDK().GetCLI()`). |
| `Test` | envtest with `WithKubeversion`. |
| `CI` | `Release` with `WithPublish: false` — generate, format, lint, vuln, envtest, build. |
| `Release` | `Release` with `WithPublish: true` — publish operator, bundle and catalog images. |

**Pins:** `sdkVersion v1.39.2`, `kubeVersion 1.36.0`, `controllerGenVersion v0.18.0`,
`kustomizeVersion v5.4.3`, `cleanCrdVersion v0.1.9`, `opmVersion v1.48.0`.

There is **no Makefile**: every generate/format/lint/test/release step routes through this module. The generated client
signatures were verified with `dagger generate -y` against CLI v1.0.0-beta.30 and the tag `2.0.20` (= commit
`e205189…`): `dag.OperatorSDK(src *Directory, clusterName string, opts ...OperatorSDKOpts) *OperatorSDK`,
`SDK().GetCLI() *Directory`, `Golang().Test(opts ...OperatorSDKGolangTestOpts) *File`, and `Release(version, registry,
repository string, opts ...OperatorSDKReleaseOpts) *OperatorSDK`. Note the module source function is `GetCLi`, but the
generated module-client method is **`GetCLI`** (capital `CLI`), and the constructor's second argument is a
cluster/project name. The default `CI` does not run OLM e2e (it needs a real cluster); add a dedicated job if required.
