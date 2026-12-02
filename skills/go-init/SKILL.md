---
name: Go Init
description: Scaffold a new Go repository with team best practices where every step (human and CI) runs through Dagger
---

# Go Init

Scaffold a new Go repository whose every build, test, lint, and release step runs through a **Dagger** pipeline, so
the same commands work identically on a laptop and in CI.

Work through the steps below **in order**. Ask **one question at a time**, and always state a recommended default so
the user can accept it with a single word.

## 1. Interview

Collect the following. Use `$ARGUMENTS` for the module path when the command supplied it.

| Question | Default |
| --- | --- |
| Module path (e.g. `github.com/owner/app`) | `$ARGUMENTS` if provided, otherwise ask |
| App name | last path segment of the module path |
| One-line description | `""` (leave blank if declined) |
| License | MIT |
| Owner / org for `CODEOWNERS` | `github.com/<owner>` derived from the module path |
| Binary or library | binary |
| Go version | latest stable (currently `1.27`) |

Do not proceed until the module path and app name are known.

## 2. Plan the substitutions

Compute the substitution values and show the user a short file tree before writing anything:

- `{{.ModulePath}}` — full module path.
- `{{.AppName}}` — app name (used for `cmd/<app>/`). Also the **Dagger module name** (kebab-case), used for `dagger module init go --name {{.AppName}}`, the SDK import path, and `dagger call {{.AppName}} <fn>`.
- `{{.Owner}}` — `@handle` or `@org/team` for `CODEOWNERS`.
- `{{.License}}` — SPDX license id (`MIT`, `Apache-2.0`, …).
- `{{.GoVersion}}` — Go toolchain version (e.g. `1.27`).
- `{{.IsBinary}}` — `true` for a binary app, `false` for a library (controls whether `cmd/` + `main.go` are created).
- `{{.DaggerModuleName}}` — PascalCase of the app name (e.g. `my-app` → `MyApp`); the exported **Go struct type** in `dagger/main.go`. It is *not* the Dagger module name.
- `{{.PackageName}}` — lowercase Go package identifier for the library root package (e.g. `my-app` → `myapp`; prefix `pkg` if it would start with a digit). Used only when `{{.IsBinary}}` = `false`.

Show the planned tree and ask the user to confirm before scaffolding.

## 3. Scaffold

Create the directory layout and copy each file from `templates/`, substituting the placeholders above:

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
- Every other template → the repository root, **except** `templates/library/**`, which is used only in library mode (see below).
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

The Dagger module is **not** scaffolded here. It is generated by `dagger module init` in step 4, under
`.dagger/modules/<app>/`, so do not create a root-level `dagger/` directory in the app module (that would break
`go build ./...`).

## 4. Dagger module init

The Dagger module is the single entry point for lint/test/build/vuln/release. Initialize it with the **current** Dagger
CLI, then overwrite the generated `main.go` with the template. Do **not** commit generated SDK bindings *as templates* —
they are produced by `dagger module init` / `dagger generate`. You **do** commit the generated bindings in the
scaffolded repo (see the commit note below).

Documented flow (Dagger CLI v1.0.0-beta.30, workspace + `dagger.toml`):

```bash
# once per workspace: install the Go SDK
dagger module install dagger.io/sdk/go

# create the module (generates dagger.toml + .dagger/modules/<app>/ + go.mod + bindings)
dagger module init go --name {{.AppName}} -y

# overwrite the generated module source with the template
cp templates/dagger/main.go .dagger/modules/{{.AppName}}/main.go

# regenerate bindings so they match the overwritten main.go
dagger generate -y
```

The module lives at `.dagger/modules/<app>/` with its own `go.mod` (`module dagger/<app>`); `dagger/main.go` imports
`dagger/<app>/internal/dagger`, so the `--name` and the import path must stay in sync.

**Commit everything `dagger module init` produced** — `dagger.toml`, `dagger-module.toml`, `dagger.lock`, and
`.dagger/modules/<app>/` including the generated `internal/dagger/` bindings and `go.sum`. Dagger does not regenerate
these at runtime, and CI's `dagger call` needs them present after checkout. The scaffolded `.gitignore` therefore does
**not** ignore `.dagger/`.

Then run the pipeline:

```bash
dagger call {{.AppName}} ci
```

See `references/dagger-pipeline.md` for the module design and the exact function set.

## 5. Verify (best effort)

Run the checks that the local tooling allows and report the exact outcome — never claim success you did not observe:

```bash
go build ./...
go vet ./...
go test -race ./...
# if the Dagger engine is reachable:
dagger call {{.AppName}} ci
```

For a library (`{{.IsBinary}}` = `false`), also verify the public package landed at the root under the right name:

```bash
test -f {{.PackageName}}.go
grep -q '^package {{.PackageName}}$' {{.PackageName}}.go
```

If `go mod tidy` is needed for the template dependencies (urfave/cli, logrus), run it; report network failures honestly.

## 6. Optional: create the remote

If the user agreed, create the GitHub repository:

```bash
gh repo create <owner>/<app> --<public|private> --source . --remote origin --push
```

## References

- `references/best-practices.md` — layout, error handling, testing, library choices.
- `references/project-layout.md` — the clean-architecture tree, the dependency rule, testing structure, and optional directories.
- `references/dagger-pipeline.md` — Dagger module design and function set.
- `references/ci-and-release.md` — GitHub Actions, Dependabot, GoReleaser, branch protection.
