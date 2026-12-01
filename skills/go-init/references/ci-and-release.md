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

## GoReleaser (v2)

`.goreleaser.yml` uses the **v2** schema. Reproducible-build settings:

- `CGO_ENABLED=0` for static binaries.
- Targets: linux + darwin, amd64 + arm64.
- `mod_timestamp: "{{ .CommitTimestamp }}"` — reproducible timestamps.
- `-trimpath` in build flags.
- ldflags `-s -w -X main.version={{.Version}}` — strip symbols, inject the version.
- `gomod.proxy: true` — use the module proxy.

Release runs **inside Dagger**, so GoReleaser does not need to be installed on the host or the runner.

## CODEOWNERS & PR template

- `.github/CODEOWNERS` assigns `* @{{.Owner}}` so every change requests the owner's review.
- `.github/PULL_REQUEST_TEMPLATE.md` prompts for a summary, a test plan, and a checklist.

## Branch protection

Recommended repository settings:

- Require the `ci` workflow to pass before merging.
- Require at least one approving review.
- Require branches to be up to date before merging.
- Restrict who can push to `main` (via CODEOWNERS + rulesets).
