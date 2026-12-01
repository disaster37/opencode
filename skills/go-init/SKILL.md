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
- `{{.AppName}}` — app name (used for `cmd/<app>/`).
- `{{.Owner}}` — `@handle` or `@org/team` for `CODEOWNERS`.
- `{{.License}}` — SPDX license id (`MIT`, `Apache-2.0`, …).
- `{{.GoVersion}}` — Go toolchain version (e.g. `1.27`).
- `{{.IsBinary}}` — `true` for a binary app, `false` for a library (controls whether `cmd/` + `main.go` are created).
- `{{.DaggerModuleName}}` — PascalCase of the app name (e.g. `my-app` → `MyApp`); the Dagger module name.

Show the planned tree and ask the user to confirm before scaffolding.

## 3. Scaffold

Create the directory layout and copy each file from `templates/`, substituting the placeholders above:

```
<app>/
├── go.mod
├── main.go                 (binary apps only)
├── Makefile
├── .golangci.yml
├── .goreleaser.yml
├── .gitignore
├── .editorconfig
├── README.md
├── CONTRIBUTING.md
├── AGENTS.md
├── cmd/<app>/main.go       (binary apps only)
├── internal/               (empty package placeholder)
├── dagger/main.go          (Dagger module — see step 4)
└── .github/
    ├── workflows/ci.yml
    ├── workflows/release.yml
    ├── dependabot.yml
    ├── CODEOWNERS
    └── PULL_REQUEST_TEMPLATE.md
```

For a library (`{{.IsBinary}}` = `false`), omit `main.go` and `cmd/<app>/`.

## 4. Dagger module init

The Dagger module is the single entry point for lint/test/build/vuln/release. Initialize it with the **current** Dagger
CLI, then overwrite the generated `main.go` with the template. Do **not** commit generated SDK bindings as templates —
they are produced by `dagger module init`.

Documented flow (Dagger CLI v1.0.0-beta.30, workspace + `dagger.toml`):

```bash
# once per workspace: install the Go SDK
dagger module install dagger.io/sdk/go

# create the module (generates dagger.toml + .dagger/modules/<name>/ + bindings)
dagger module init go --name <DaggerModuleName>

# overwrite the generated module source with the template
cp templates/dagger/main.go .dagger/modules/<name>/main.go
```

Then run the pipeline:

```bash
dagger call <DaggerModuleName> ci
```

See `references/dagger-pipeline.md` for the module design and the exact function set.

## 5. Verify (best effort)

Run the checks that the local tooling allows and report the exact outcome — never claim success you did not observe:

```bash
go build ./...
go vet ./...
# if the Dagger engine is reachable:
dagger call <DaggerModuleName> ci
```

If `go mod tidy` is needed for the template dependencies (urfave/cli, logrus), run it; report network failures honestly.

## 6. Optional: create the remote

If the user agreed, create the GitHub repository:

```bash
gh repo create <owner>/<app> --<public|private> --source . --remote origin --push
```

## References

- `references/best-practices.md` — layout, error handling, testing, library choices.
- `references/dagger-pipeline.md` — Dagger module design and function set.
- `references/ci-and-release.md` — GitHub Actions, Dependabot, GoReleaser, branch protection.
