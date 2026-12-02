# CI & Release

The GitHub Actions workflows are **thin wrappers**: they check out the code, install Dagger, and call the same Dagger
functions you run locally. No build logic lives in YAML.

## `ci.yml`

Runs on every push and pull request. It checks out the code, installs the Dagger CLI, and runs the aggregate pipeline:

```yaml
- run: dagger call <app> ci
```

`dagger call <app> ci` = Lint + Test (`-race`) + Build + Vuln. If it passes locally, it passes here.

## `release.yml`

Runs on tags matching `v*`. It needs full git history (`fetch-depth: 0`) and a GitHub token so GoReleaser can create
the release and upload artifacts:

```yaml
- run: dagger call <app> release --github-token=env:GITHUB_TOKEN
```

The Go module cache and goreleaser cache are mounted as Dagger cache volumes so repeat runs are fast.

## Dependabot

`.github/dependabot.yml` tracks two ecosystems:

- `gomod` — Go module updates.
- `github-actions` — workflow action updates.

A **service with a UI** uses `templates/service/.github/dependabot.yml`, which adds a third ecosystem:

- `npm` at directory `/web` — Nuxt/UI dependency updates.

The operator needs no extra file: the base `gomod` + `github-actions` config already covers it.

## GoReleaser (v2)

`.goreleaser.yml` uses the **v2** schema. Reproducible-build settings:

- `CGO_ENABLED=0` for static binaries.
- Targets: linux + darwin, amd64 + arm64.
- `mod_timestamp: "{{ .CommitTimestamp }}"` — reproducible timestamps.
- `-trimpath` in build flags.
- ldflags `-s -w -X main.version={{.Version}}` — strip symbols, inject the version.
- `gomod.proxy: true` — use the module proxy.

Release runs **inside Dagger**, so GoReleaser does not need to be installed on the host or the runner.

## Service UI release

For a **service with a UI**, the release path builds the UI inside Dagger:

- `Dagger Release` calls `sourceWithUI()` first: the `Dudesons/nodejs` module runs `build:nuxt` (`nuxt generate`), and
  its `.output/public` is injected into `internal/web/static`. GoReleaser then runs in a **Go-only** container.
- `.goreleaser.yml` `before.hooks` therefore keep only `go mod tidy`; the npm hooks are gone because the UI is already
  injected. A local `goreleaser` run **without** Dagger must run `npm --prefix web run build` first.
- `Dockerfile` is multi-stage: a Node stage runs the Nuxt build and copies `.output/public` into `internal/web/static`,
  then a Go stage compiles with the assets baked in, then a distroless runtime (the non-Dagger path).
- `ci.yml` still calls `dagger call <app> ci`; the service module adds `frontend-test` to the aggregate.
- `release.yml` calls `dagger call <app> release --github-token=env:GITHUB_TOKEN`.
- Add the `npm` ecosystem (directory `/web`) to Dependabot via `templates/service/.github/dependabot.yml`.

**GoReleaser token gap:** the daggerverse module `github.com/goreleaser/goreleaser@v2.10.2` cannot accept
`GITHUB_TOKEN` (its `run(context, args)` has no secret input), so `Release` is a thin local wrapper that mounts the
token as a Dagger secret.

## Operator release

Operators have **no Makefile**; CI and release route entirely through Dagger:

```yaml
# ci.yml
- run: dagger call <app> --src . ci --version 0.0.0
```

```yaml
# release.yml (on tags v*)
- run: |
    dagger call <app> --src . release \
      --version "${GITHUB_REF_NAME}" \
      --registry-username env:REGISTRY_USERNAME \
      --registry-password env:REGISTRY_PASSWORD
```

- `--src .` is a **constructor** argument, so it comes **before** the function name. Flag placement can vary slightly
  by Dagger CLI version; verify with `dagger call --help`.
- `ci` runs generate/format/lint/vuln plus the **envtest** suite (with the pinned Kubernetes version) and a build; it
  does not publish.
- `release` publishes the operator image, the OLM **bundle** and the **catalog** images; it needs `fetch-depth: 0` and
  the registry secrets `REGISTRY_USERNAME`/`REGISTRY_PASSWORD`.
- The default `ci` does **not** run OLM e2e (it needs a real cluster); add a dedicated job if required.

## CODEOWNERS & PR template

- `.github/CODEOWNERS` assigns `* @{{.Owner}}` so every change requests the owner's review.
- `.github/PULL_REQUEST_TEMPLATE.md` prompts for a summary, a test plan, and a checklist.

## Branch protection

Recommended repository settings:

- Require the `ci` workflow to pass before merging.
- Require at least one approving review.
- Require branches to be up to date before merging.
- Restrict who can push to `main` (via CODEOWNERS + rulesets).
