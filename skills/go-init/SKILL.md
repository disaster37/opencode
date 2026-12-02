---
name: Go Init
description: Scaffold a new Go repository (archetypes cli, library, service, operator) with team best practices where every step (human and CI) runs through Dagger
---

# Go Init

Scaffold a new Go repository whose every build, test, lint, and release step runs through a **Dagger** pipeline, so
the same commands work identically on a laptop and in CI.

There are **four archetypes**: `cli` (a binary CLI), `library` (a reusable Go module), `service` (an HTTP API with an
optional embedded Nuxt UI), and `operator` (a Kubernetes operator). Work through the steps below **in order**. Ask
**one question at a time**, and always state a recommended default so the user can accept it with a single word.

## 1. Interview

Collect the following. Use `$ARGUMENTS` for the module path when the command supplied it.

| Question | Default |
| --- | --- |
| Archetype | `cli` |
| Module path (e.g. `github.com/owner/app`) | `$ARGUMENTS` if provided, otherwise ask |
| App name | last path segment of the module path |
| One-line description | `""` (leave blank if declined) |
| License | MIT |
| Owner / org for `CODEOWNERS` | `github.com/<owner>` derived from the module path |
| Go version | latest stable (currently `1.27`) |

For a **service**, also ask:

| Question | Default |
| --- | --- |
| Add a Nuxt 4 + Nuxt UI v4 UI? | no |

For an **operator**, also ask:

| Question | Default |
| --- | --- |
| Project name | `<app>-operator` |
| API domain | `example.com` |
| API group | `demo` |
| API version | `v1` |
| Kind | `Demo` |
| OCI registry | `ghcr.io` |
| Repository | `<owner>/<app>` |

The operator is **CRD-only** (no web UI) and defaults to a multiphase `Demo` custom resource that owns a `ConfigMap`
and a `Deployment`.

Do not proceed until the archetype, module path, and app name are known.

## 2. Plan the substitutions

Compute the substitution values and show the user a short file tree before writing anything:

- `{{.Archetype}}` — `cli`, `library`, `service`, or `operator`.
- `{{.ModulePath}}` — full module path.
- `{{.AppName}}` — app name (used for `cmd/<app>/`). Also the **Dagger module name** (kebab-case), used for `dagger module init go --name {{.AppName}}`, the SDK import path, and `dagger call {{.AppName}} <fn>`.
- `{{.Owner}}` — `@handle` or `@org/team` for `CODEOWNERS`.
- `{{.License}}` — SPDX license id (`MIT`, `Apache-2.0`, …).
- `{{.GoVersion}}` — Go toolchain version (e.g. `1.27`).
- `{{.IsBinary}}` — `true` for the `cli` archetype, `false` for `library` (controls whether `cmd/` + `main.go` are created). Only the `cli`/`library` split uses it; `service` and `operator` use their own trees (see step 3) and do not set it.
- `{{.DaggerModuleName}}` — PascalCase of the app name (e.g. `my-app` → `MyApp`); the exported **Go struct type** in `dagger/main.go`. It is *not* the Dagger module name.
- `{{.DaggerPackageName}}` — the **Go package identifier** of the generated Dagger module (e.g. `my-app` → `my_app`, `demo` → `demo`): the app name with non-identifier characters replaced by `_`. The Go SDK generates `<pkg>.go` files with this package name, so the archetype `dagger/main.go` template must declare `package {{.DaggerPackageName}}` (the Dagger CLI v1 Go SDK no longer uses `package main`).
- `{{.PackageName}}` — lowercase Go package identifier for the library root package (e.g. `my-app` → `myapp`; prefix `pkg` if it would start with a digit). Used only when `{{.IsBinary}}` = `false`.
- `{{.HasUI}}` — `true` when a service includes the Nuxt UI (`web/`), else `false`.
- `{{.ServicePort}}` — default HTTP listen address, computed as `:8080`. It becomes the `defaultAddr` const in `internal/config`, i.e. the default for the `APP_ADDR` environment variable. The shared `templates/internal/config/config.go` is rendered for **every** archetype, so `{{.ServicePort}}` is substituted to `:8080` even for `cli`/`library`; the `Addr`/`APP_ADDR` field is simply unused outside the `service` archetype (the value is inert, not harmful).
- `{{.Version}}` — the **release** version (git tag / GoReleaser); unrelated to the CRD API version.
- Operator only: `{{.ProjectName}}`, `{{.Domain}}`, `{{.Group}}`, `{{.GroupPackage}}` (lowercase/sanitized Go package identifier for the group, e.g. `demo`; used as the import alias `{{.GroupPackage}}v1`, e.g. `demov1`), `{{.APIVersion}}` (the **CRD API version**, e.g. `v1`), `{{.Kind}}`, `{{.KindLower}}` (lowercase kind, e.g. `Demo` → `demo`), `{{.Registry}}`, `{{.Repository}}`.

Show the planned tree for the chosen archetype (see step 3, or `references/project-layout.md`) and ask the user to
confirm before scaffolding.

## 3. Scaffold

Create the directory layout and copy each file from `templates/`, substituting the placeholders above.

### CLI and library (existing)

The default CLI tree:

```
<app>/
├── go.mod
├── Makefile
├── .golangci.yml
├── .goreleaser.yml
├── .gitignore
├── .editorconfig
├── README.md
├── CONTRIBUTING.md
├── AGENTS.md
├── cmd/<app>/main.go              (binary apps only)
├── internal/
│   ├── domain/                    entities, repository interfaces, sentinel errors
│   ├── repository/                storage implementations (in-memory by default)
│   ├── service/                   use cases / business logic
│   ├── handler/                   inbound adapters (CLI; add HTTP/gRPC here)
│   └── config/                    configuration loading
└── .github/
    ├── workflows/ci.yml
    ├── workflows/release.yml
    ├── dependabot.yml
    ├── CODEOWNERS
    └── PULL_REQUEST_TEMPLATE.md
```

Dependencies point inward: `handler ──▶ service ──▶ domain ◀── repository`. The domain owns
the storage interfaces and imports no framework; the repository implements them; the handler
translates transport input; `cmd/` only wires the graph; `config` is loaded in `main` and
injected. See `references/project-layout.md` for the full rationale, testing structure, and
the optional directories described below.

`pkg/`, `api/`, `config/`, `migrations/`, `scripts/`, and `tests/` are **optional**: create
them only when a real need appears, never to fill out the tree.

**Copy mapping** (with substitutions applied):

- `templates/main.go` → `cmd/<app>/main.go` for binary apps.
- `templates/internal/**` → `internal/**`.
- Every other template → the repository root, **except** `templates/library/**`, `templates/service/**`, and `templates/operator/**`, which are used only in their archetype (see below).
- `templates/dagger/main.go` is consumed by step 4 (the Dagger module); it is **not** copied into the app module.

For a library (`{{.IsBinary}}` = `false`):

```
<app>/
├── {{.PackageName}}.go       stable public API (from templates/library/package.go)
├── internal/
│   ├── domain/               entities, repository interfaces, sentinel errors
│   ├── repository/           storage implementations
│   └── service/              use cases and business rules
├── go.mod, Makefile, .golangci.yml, .goreleaser.yml, .gitignore, .editorconfig
├── README.md, CONTRIBUTING.md, AGENTS.md   (library variants)
└── .github/                  workflows, Dependabot, CODEOWNERS, PR template
```

- Omit `cmd/<app>/`, `internal/handler/`, and `internal/config/`.
- Copy `templates/library/README.md`, `templates/library/CONTRIBUTING.md`, and `templates/library/AGENTS.md` over the
  root versions.
- Copy `templates/library/package.go` to `{{.PackageName}}.go` at the module root; this is the stable public package.
- The default `.goreleaser.yml` and `.github/workflows/release.yml` target a binary; adapt or remove them for a library
  release process.

### Service

The service reuses the shared domain/repository/service/config slice and adds an HTTP handler, an embedded-SPA
adapter, and an optional Nuxt UI under `web/`. See `references/webapp.md` for the UI internals.

```
<app>/
├── cmd/<app>/main.go              net/http server: config → repo → service → handler → web
├── internal/
│   ├── domain/  repository/  service/  config/   (shared templates/internal/**)
│   ├── handler/                    HTTP adapter (net/http)
│   └── web/
│       ├── web.go                  //go:embed all:static + SPA file server
│       └── static/index.html        placeholder until the UI is built
├── web/                            Nuxt 4 + Nuxt UI source (only when {{.HasUI}})
├── .goreleaser.yml                 service variant (Go-only hooks; Dagger injects the UI first)
├── Dockerfile                      multi-stage: Node UI → Go build → distroless
├── .dockerignore
└── README.md, CONTRIBUTING.md, AGENTS.md   (service variants)
```

**Copy mapping:**

- `templates/service/main.go` → `cmd/<app>/main.go`.
- Shared `templates/internal/{domain,repository,service,config}` → `internal/**`.
- `templates/service/internal/handler/http.go` (+ `_test.go`) → `internal/handler/`.
- `templates/service/internal/web/**` → `internal/web/**`.
- If `{{.HasUI}}`: `templates/service/web/**` → `web/**`, substituting placeholders in **every** file including `web/package-lock.json` (its two `name` fields are `{{.AppName}}-web` and must be substituted alongside `web/package.json`), and use `templates/dagger/service/main.go` in step 4.
- If no UI: do **not** copy `web/`; use the base `templates/dagger/main.go` in step 4 (skip `frontend-*`). The
  placeholder `internal/web/static/index.html` still keeps `//go:embed all:static` compiling.
- `templates/service/{Dockerfile,.dockerignore,.goreleaser.yml,README.md,CONTRIBUTING.md,AGENTS.md}` → the repository
  root, overriding the base docs and `goreleaser`.
- Keep the base `.github/**`, `.golangci.yml`, `.gitignore`, `.editorconfig`, `Makefile`, and `go.mod` from
  `templates/`.
- With a UI, also copy `templates/service/.github/dependabot.yml` over the base `.github/dependabot.yml` so the `npm`
  ecosystem (directory `/web`) is tracked alongside `gomod` and `github-actions`.

### Operator

The operator uses the **operator-sdk layout** (`api/`, `internal/controller/`, `config/`, `cmd/`), not the
domain/service/repository slice. Dagger replaces the generated `Makefile`. See `references/operator.md` for the
reconciler internals.

Bootstrap sequence (the Dagger module is scaffolded **first**, in step 4):

1. Scaffold the Dagger module (step 4), then export the pinned operator-sdk CLI:

   ```bash
   dagger call {{.AppName}} --src . get-cli export --path ./bin
   ```

2. Generate the baseline in a temp dir with the pinned CLI (flag names may vary by CLI version; use `--help` if
   needed):

   ```bash
   tmp=$(mktemp -d)
   (cd "$tmp" && "$OLDPWD/bin/operator-sdk" init --domain {{.Domain}} --repo {{.ModulePath}} --project-name {{.ProjectName}} --plugins go/v4)
   (cd "$tmp" && "$OLDPWD/bin/operator-sdk" create api \
       --group {{.Group}} --version {{.APIVersion}} --kind {{.Kind}} --resource --controller)
   ```

3. Merge the baseline into the repo **without clobbering** `.dagger/`, `dagger.toml`, or `dagger.lock`; then overlay
   the team templates:

   ```bash
   rsync -a --ignore-existing "$tmp/" ./
   cp -r <skill>/templates/operator/. .
   ```

4. Delete the generated Makefile, regenerate **both** manifests and deepcopy, and tidy:

   ```bash
   rm -f Makefile
   ./bin/controller-gen rbac:roleName={{.ProjectName}} \
     crd:generateEmbeddedObjectMeta=true webhook \
     paths=./... output:crd:artifacts:config=config/crd/bases
   ./bin/controller-gen object:headerFile=hack/boilerplate.go.txt paths=./...
   go mod tidy
   ```

   The overlay's `{{.KindLower}}_types.go` adds `spec.size`/`spec.image`/`spec.message` and the embedded multiphase
   status, and the controllers add RBAC markers, so the `operator-sdk create api` baseline
   `config/crd/bases/*.yaml` and `config/rbac/role.yaml` are stale. `controller-gen rbac…` /
   `controller-gen object…` must run **after** the overlay for `dagger call {{.AppName}} --src . test` to
   start envtest against the current CRD and RBAC. (`dagger call {{.AppName}} --src . ci --version 0.0.0`
   regenerates the same manifests via `Release` → `GenerateManifests`, but `test` alone uses whatever is
   checked in, so the bootstrap must regenerate them once.) The `crd:generateEmbeddedObjectMeta=true` flag
   matches `GenerateManifests`; the `rbac:roleName` is the `PROJECT` `projectName` ({{.ProjectName}}).

Keep the generated `PROJECT`, `go.mod`, `Dockerfile`, `hack/boilerplate.go.txt`, and `config/**`; `bundle/**` is
produced by the Dagger `Release` function, never by hand. The overlay supplies `VERSION`, `.golangci.yml`,
`.gitignore`, `.editorconfig`, `.github/workflows/{ci,release}.yml`, the docs, `cmd/main.go`, the API types, and the
controllers.

### Dagger module location (all archetypes)

The Dagger module is **not** scaffolded with the app tree. It is generated by `dagger module init` in step 4, under
`.dagger/modules/<app>/`, so do not create a root-level `dagger/` directory in the app module (that would break
`go build ./...`).

## 4. Dagger module init

The Dagger module is the single entry point for lint/test/build/vuln/release. Initialize it with the **current** Dagger
CLI, then overwrite the generated `main.go` with the archetype-specific template. Do **not** commit generated SDK
bindings *as templates* — they are produced by `dagger module init` / `dagger generate`. You **do** commit the generated
bindings in the scaffolded repo (see the commit note below).

### Dagger module selection policy

Before writing any container logic, choose a module in this order and **record the decision in a comment** next to the
code:

1. **Prefer `github.com/disaster37/dagger-library-go` (v3) modules first.** Relevant modules: `golang` (build, test,
   lint, vulncheck, format, ci), `operator-sdk` (pinned operator-sdk/controller-gen/kustomize/opm, envtest, OLM
   release), `image` (oci builds), `git-module` (git helpers), `codecov` (coverage upload), `helm` (chart packaging).
2. **Then search `https://daggerverse.dev/search`** for the best existing module before writing anything.
3. **Only then implement a local module/function**, and document in a comment why no existing module fit.

The base and service local modules are therefore **thin composition layers** over these libraries, not
reimplementations: they wire the library objects together and add only the glue (e.g. the `-race` test wrapper and the
token-aware GoReleaser wrapper).

The chosen module clients for this skill:

| Module | Source | Used for |
| --- | --- | --- |
| golang | `github.com/disaster37/dagger-library-go/golang@v0.0.24` | Go toolchain, lint, test, vulncheck, build |
| nodejs | `github.com/Dudesons/daggerverse/nodejs@v0.8.0` | Nuxt install/lint/test/`build:nuxt` (service with UI) |
| operator-sdk | `github.com/disaster37/dagger-library-go/operator-sdk@2.0.20` | operator CLI, envtest, OLM release |

> **Published tags only.** `github.com/disaster37/dagger-library-go` publishes `golang` as `v0.0.24` (not `v3.0.0`)
> and `operator-sdk` as `2.0.20`. The `v3.0.0`/"v3 branch" refs used by earlier drafts are not tags and do not resolve
> for users; they only worked because a local checkout happened to have the branch checked out.

> **Note:** the daggerverse module `github.com/Dudesons/daggerverse/node@v0.7.0` was the first choice, but it cannot be
> used as a Go module client in Dagger CLI v1.0.0-beta.30: its root object is named `Node`, which collides with the
> core `Node` type, so `dagger module client add` emits only `dagger.gen.go` with **no callable bindings**. The same
> author's `nodejs@v0.8.0` exposes the identical API (`withSource`, `withNpm`, `install`, `lint`, `test`, `run`,
> `directory`, `do`) under the non-colliding object name `Nodejs`, so it is used instead.

Documented flow (verified against Dagger CLI v1.0.0-beta.30, workspace + `dagger.toml`):

```bash
# once per workspace: install the Go SDK (creates dagger.toml if absent)
dagger module install dagger.io/sdk/go

# create the module (generates .dagger/modules/<app>/ + go.mod + bindings)
dagger module init go --name {{.AppName}} -y

# add the module clients (run from .dagger/modules/<app>/ so they bind to the
# module's scope, not the workspace root):
dagger module client add github.com/disaster37/dagger-library-go/golang@v0.0.24 --sdk=go -y
# service with UI only:
dagger module client add github.com/Dudesons/daggerverse/nodejs@v0.8.0 --sdk=go -y
# in dagger.toml, under [sdks.go.scopes.".dagger/modules/<app>".settings]:
#   globalClient = true
dagger generate -y

# create the module directory, then overwrite the generated source with the
# archetype template and regenerated bindings:
#   .dagger/modules/<app>/main.go   <- the chosen templates/dagger/**/main.go
#   .dagger/modules/<app>/dagger-module.toml  (generation-owned; do not edit)
dagger generate -y
```

The `--name` is the **Dagger module name** (kebab-case), the same value used for `dagger call {{.AppName}} <fn>`.
The Go SDK generates the module source as `package <pkg>` (see `{{.DaggerPackageName}}`), **not** `package main`, and
exposes the core API through `dagger.io/dagger/core` — so the archetype templates import `core`, use `core.NewContainer()`
/ `core.NewCacheVolume()`, and take `ws *core.Workspace` in `New`. Binding generation fails with
`import "dagger/<app>" is a program, not an importable package` if the module source is left as `package main`.

Choose the module source by archetype (copy it over `.dagger/modules/{{.AppName}}/main.go`):

- **CLI / library / service without UI** — `templates/dagger/main.go` (functions `lint`, `test`, `build`, `vuln`, `ci`, `release`).
  A thin composition over the `golang` client: `Lint`/`Vuln` delegate to `Golang.Lint`/`Golang.Vulncheck`; `Test`/`Build`
  run on `Golang.Container()`; `Release` is a thin token-aware GoReleaser wrapper (see the gap below).
- **Service with UI** — `templates/dagger/service/main.go`, composing the `golang` and `nodejs` clients. Adds
  `frontend-test`; `build` and `release` first generate the UI (`.output/public`) and inject it into
  `internal/web/static`, then run Go. Functions: `lint`, `frontend-test`, `test`, `build`, `vuln`, `ci`, `release`.
- **Operator** — `templates/dagger/operator/main.go`. The pinned operator-sdk module is added as a **module client**
  (there is no `dagger-module.toml` overlay to merge — `dagger generate` owns `[[dependencies]]`):

  ```bash
  # register the operator-sdk module in the demo-op scope, then enable the `dag` global
  dagger module client add github.com/disaster37/dagger-library-go/operator-sdk@2.0.20 --sdk=go -y
  # in dagger.toml, under [sdks.go.scopes.".dagger/modules/<app>".settings]:
  #   globalClient = true
  dagger generate -y
  ```

  The operator `main.go` builds the sdk object with `dag.OperatorSDK(src, projectName, operatorsdk.OperatorSDKOpts{…})`
  (the opts type is imported from `dagger/<app>/internal/dagger/clients/operator-sdk`), and calls
  `m.operator().SDK().GetCLI()` (the module source function is `GetCLi`, but the generated module-client method is
  **`GetCLI`**, capital `CLI` — verify with `dagger generate`). The constructor takes `src *core.Directory`, so every
  invocation is `dagger call {{.AppName}} --src . <fn>`. It exposes the pinned CLI via `get-cli`, envtest via `test`,
  and publishing via `release` — there is no Makefile.

**GoReleaser token gap:** the daggerverse module `github.com/goreleaser/goreleaser@v2.10.2` exists, but its
`run(context, args)` takes no secret/token input, so it cannot inject `GITHUB_TOKEN` securely. The base/service
templates therefore keep a thin wrapper that runs `goreleaser release` in the official image with
`GITHUB_TOKEN` mounted as a Dagger secret — this is the documented reason no upstream module fit.

The generated client package for the `golang` client is `dagger/<app>/internal/dagger/clients/golang` (package
`golang`), and its actual v0.0.24 surface is `dag.Golang(src *core.Directory, opts ...golangclient.GolangOpts) *Golang`
(no ctx/error), `Container() *core.Container` (exposed field; workdir `/src`), `Lint(ctx, opts ...GolangLintOpts)
(string, error)`, `Vulncheck(ctx) (string, error)`, `Build(opts ...GolangBuildOpts) *core.Directory`, `Test(ctx, opts
...GolangTestOpts) (string, error)` (**a String, not a File**), and `Format() *core.Directory`. There is **no `Ci` and no
`WithSource`** in v0.0.24; the scaffold composes `Ci` locally and rebinds the service source by mounting it over `/src`.
For the `nodejs` client the
package is `dagger/<app>/internal/dagger/clients/nodejs` (package `nodejs`), exposing `dag.Nodejs()`, then
`WithVersion(version string, opts ...NodejsWithVersionOpts)`, `WithSource(src *core.Directory,
NodejsWithSourceOpts{Persisted: true})`, `WithNpm()`, `Install()`, `Lint()`, `Test()`, `Run(command []string,
captureOutput bool)`, `Directory(NodejsDirectoryOpts{Path: …})`, and `Do(ctx) (string, error)`.

**Call order is fixed: `WithVersion` → `WithSource` → `WithNpm` → `Install`.** `dag.Nodejs()` returns an
unconfigured object; `WithVersion` sets the base container (`node:<version>-alpine`, the module default `image` is
`node`) and every later call dereferences that container, so `WithVersion` must come first. `WithNpm()` must precede
`Install()`: `Install()` runs `<PkgMgr> install` and `WithNpm()` is what sets `PkgMgr` to `npm`.

The module lives at `.dagger/modules/<app>/` with its own `go.mod` (`module dagger/<app>`); the generated
`dagger.gen.go` and `cmd/<app>-dispatch/` import `dagger/<app>` and `dagger/<app>/internal/dagger`, so the `--name`
and the import path must stay in sync.

**Commit everything `dagger module init` produced** — `dagger.toml`, `dagger-module.toml`, `dagger.lock`, and
`.dagger/modules/<app>/` including the generated `dagger.gen.go`, `internal/dagger/` bindings, `cmd/`, and `go.sum`.
Dagger does not regenerate these at runtime, and CI's `dagger call` needs them present after checkout. The scaffolded
`.gitignore` therefore does **not** ignore `.dagger/`.

Then run the pipeline (non-operator archetypes):

```bash
dagger call {{.AppName}} ci
```

See `references/dagger-pipeline.md` for the module design and the exact function set.

## 5. Verify (best effort)

Run the checks that the local tooling allows and report the exact outcome — never claim success you did not observe.

**CLI / library:**

```bash
go build ./...
go vet ./...
go test -race ./...
# if the Dagger engine is reachable:
dagger call {{.AppName}} ci
```

**Service** (with UI where applicable):

```bash
go build ./...
go vet ./...
go test -race ./...
# if UI: install deps first (npm ci when web/package-lock.json exists, else npm install)
npm --prefix web ci               # or: npm --prefix web install
npm --prefix web run build        # if UI: fills internal/web/static
npm --prefix web run typecheck    # if UI
npm --prefix web run test         # if UI
go build ./...                    # again, now embedding the real UI
# if the Dagger engine is reachable:
dagger call {{.AppName}} ci
```

**Operator:**

```bash
gofmt -l .
go vet ./...
# pure unit tests (builder functions), no envtest needed:
go test -run 'TestBuild' ./internal/controller/...
# full envtest suite (needs KUBEBUILDER_ASSETS pointing at the envtest binaries):
go test ./...
# if the Dagger engine, operator-sdk CLI, envtest assets, and network are available:
dagger call {{.AppName}} --src . test
dagger call {{.AppName}} --src . ci --version 0.0.0
```

Note that `-short` is **not** honored by the controller suite: `TestControllers` still runs and `EnvTestSuite.SetupSuite`
starts envtest, so there is no `-short` escape hatch — select unit tests with `-run` instead, or let Dagger provide the
envtest assets via `dagger call {{.AppName}} --src . test`.

Report honestly if the Dagger engine, the operator-sdk CLI, the envtest assets, or the network are unavailable rather
than implying the pipeline ran.

For a library (`{{.IsBinary}}` = `false`), also verify the public package landed at the root under the right name:

```bash
test -f {{.PackageName}}.go
grep -q '^package {{.PackageName}}$' {{.PackageName}}.go
```

If `go mod tidy` is needed for the template dependencies (urfave/cli, logrus, controller-runtime), run it; report
network failures honestly.

## 6. Optional: create the remote

If the user agreed, create the GitHub repository:

```bash
gh repo create <owner>/<app> --<public|private> --source . --remote origin --push
```

## References

- `references/best-practices.md` — layout, error handling, testing, library choices, Nuxt UI v4, operator rules.
- `references/project-layout.md` — the clean-architecture tree, the dependency rule, testing structure, and optional directories.
- `references/dagger-pipeline.md` — Dagger module design, including the service/webapp and operator modules.
- `references/ci-and-release.md` — GitHub Actions, Dependabot, GoReleaser, branch protection.
- `references/webapp.md` — the Nuxt + Go-embed service UI: build order, embed directive, SPA handler, Nuxt UI v4 conventions.
- `references/operator.md` — the operator archetype: operator-sdk baseline + overlay, multiphase reconciler, envtest, Dagger module.
