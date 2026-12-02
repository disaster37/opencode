# Go Best Practices

Conventions for repositories scaffolded by the `go-init` skill. When in doubt, prefer the **established library** over
hand-rolled code — the standard library first, then the curated libraries below.

## Layout

The scaffold is a **clean-architecture** vertical slice. See `references/project-layout.md` for the full tree,
rationale, testing structure, and the optional directories.

| Package | Responsibility |
| --- | --- |
| `cmd/<app>/` | Composition only: load config, wire the graph, run. No business logic. |
| `internal/handler/` | Inbound adapters: translate CLI/HTTP input into service calls and render output. |
| `internal/service/` | Use cases / business rules; orchestrates domain entities and repositories. |
| `internal/domain/` | Entities, sentinel errors, and the interfaces the domain needs. |
| `internal/repository/` | Implement the storage interfaces the domain owns; map storage rows to domain entities. |
| `internal/config/` | Load all process configuration in one place (service: `APP_ADDR`, default `:8080`). |
| `internal/web/` | Service only: embed the built SPA (`//go:embed all:static`), SPA fallback, cache headers. |
| `web/` | Service only: the Nuxt 4 + Nuxt UI source that generates `internal/web/static`. |
| `api/` + `internal/controller/` | Operator only: CRD types and the controller-runtime reconciler. |

- **Dependency rule:** `handler → service → domain ← repository`. The domain owns the interfaces
  (`GreetingRepository`) and imports no framework or application package.
- `cmd/` is **wiring only**; put logic in `internal/`.
- `internal/` is not importable outside the module, which keeps the public surface intentional.
- Name packages for what they provide (`internal/server`, `internal/config`), not for what they are (`internal/utils`).
- `pkg/` is for code genuinely imported by other modules. When unsure, keep it in `internal/`.
- `api/`, `migrations/`, `scripts/`, and `tests/integration/` are added **when needed**, not by default (in operator
  mode, `api/` and `config/` are part of the generated operator-sdk layout, not optional).
- A library exposes a stable root package and keeps `internal/` as an implementation detail.

## Error handling

- Return errors; do not panic in library code. Panic only for genuinely unrecoverable programmer errors at startup.
- Wrap errors with context: `fmt.Errorf("load config: %w", err)`. Preserve the chain so `errors.Is` / `errors.As` work.
- Handle every returned error. Do not assign to `_` unless the value is genuinely irrelevant and you say why.
- Define sentinel errors (`var ErrNotFound = errors.New(...)`) for conditions callers must branch on.

## Context

- Accept `context.Context` as the **first** parameter of any function that does I/O, blocks, or calls another such
  function. Never store a `context.Context` in a struct.
- Propagate the caller's context; do not create `context.Background()` deep in a call stack.
- Respect cancellation: check `ctx.Err()` in loops and pass `ctx` to every downstream call.

## Testing

- Prefer **table-driven** tests: a slice of `{name, input, want}` cases iterated with `t.Run`.
- Run with the race detector: `go test -race ./...`. The Dagger `Test` function always enables `-race`.
- Test behavior, not implementation. Cover the happy path and the edge cases (empty, nil, boundary, error).
- Use `testify` (`assert`/`require`) where it genuinely improves readability; plain `t.Fatalf` is fine for small tests.
- Keep tests fast and hermetic — no network, no external services.

## Commits & versioning

- **Conventional Commits**: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, `build:`, `ci:`.
- **Semantic Versioning** for releases; GoReleaser derives the version from the git tag.
- One logical change per commit; the message explains *why*, the diff shows *what*.

## Library preferences

| Concern | Library | Notes |
| --- | --- | --- |
| Logging | `github.com/sirupsen/logrus` | Structured, leveled logging. |
| Config | `github.com/spf13/viper` | Files + env + flags, layered. |
| HTTP server | `net/http` (stdlib) | The scaffold uses the standard library. Reach for a framework such as `github.com/cloudwego/hertz` only when a high-throughput service genuinely needs it. |
| CLI | `github.com/urfave/cli/v2` | Command/flag parsing with a clean API. |
| Testing assertions | `github.com/stretchr/testify` | Where it adds value. |

Prefer these over hand-rolled equivalents, and prefer the standard library over all of them when it is sufficient.

## Dagger module selection

When adding any Dagger functionality, choose in this order and **record the decision in a comment**:

1. **Prefer `github.com/disaster37/dagger-library-go` modules first** (`golang@v0.0.24`, `operator-sdk@2.0.20`,
   `image`, `git-module`, `codecov`, `helm`). Use the **published tags**: `golang` is published as `v0.0.24` and
   `operator-sdk` as `2.0.20` (the `v3.0.0`/"v3 branch" refs do not exist as tags and will not resolve for users).
2. **Then search `https://daggerverse.dev/search`** for the best existing module.
3. **Only then implement a local function**, documenting why no existing module fit.

The scaffold's Dagger modules are **thin composition layers** over these libraries, not reimplementations. Module map:

| Module | Source | Used for | Why |
| --- | --- | --- | --- |
| golang | `github.com/disaster37/dagger-library-go/golang@v0.0.24` | Go toolchain, lint, test, vulncheck, build | First-party library; toolchain from `go.mod`, caching, private modules. |
| nodejs | `github.com/Dudesons/daggerverse/nodejs@v0.8.0` | Nuxt install/lint/test/`build:nuxt` | Best daggerverse Node module; identical API to `Dudesons/node` but a non-colliding object name. |
| operator-sdk | `github.com/disaster37/dagger-library-go/operator-sdk@2.0.20` | operator CLI, envtest, OLM release | First-party library; pins the operator toolchain. |
| (local) GoReleaser wrapper | `goreleaser/goreleaser` image | tag-driven release | **Gap:** `github.com/goreleaser/goreleaser@v2.10.2` has no secret/token input on `run`, so a thin wrapper injects `GITHUB_TOKEN` as a Dagger secret. |

Two local functions are deliberate glue the libraries do not provide: the `-race` test wrapper (the golang library's
`Test` does not pass `-race`) and the token-aware GoReleaser wrapper above. Everything else delegates.

## Service UI (Nuxt 4 + Nuxt UI v4)

When the service ships a UI, follow `references/webapp.md` and the rules below:

- `UApp` must wrap the app root (`app/app.vue`); toasts, tooltips, and overlays depend on it.
- `UModal` is **controlled**: `v-model:open="show"`, not `v-model="show"`.
- `UTable` takes `:data` and `:columns`; the column type is `TableColumn<T>` from `@nuxt/ui`.
- Keep `ui.fonts: false` (avoids a root-level `_fonts/` dir) and `app.buildAssetsDir: '/assets/'` in `nuxt.config.ts`.
- Icons come from `@iconify-json/lucide` (`i-lucide-*`); include the collection as a dev dependency.
- `//go:embed all:static`, not `static/*` — Vite emits `_`-prefixed chunks.

## Operator rules

- Use the operator-sdk-extra **`v3` multiphase** reconciler; do not hand-roll a reconcile loop. Each step builds the
  expected object and reads the current one.
- The status embeds the default multiphase status (`multiphase.DefaultMultiPhaseObjectStatus`, `json:",inline"`); do
  not redeclare the fields.
- Every step applies with a stable Server-Side Apply `FieldManager` (`common.FieldManager`). Changing it orphans every
  field applied under the old name — treat it as part of the API contract.
- Do **not** hand-roll finalizer logic; declare `shared.FinalizerName` and let the multiphase reconciler drive it.
- `InjectTypeMeta` is a safety net on builder-constructed objects: SSA rejects patches without `apiVersion`/`kind`, so
  it fills them from the scheme if a builder forgot. The sample builders already set `TypeMeta` explicitly.
- envtest has **no kubelet** and no operand controllers, so the `Ready` condition never becomes `True`. Wait for the
  reason to leave `Initialize`, not for `Ready=True`.
- The CRD plural marker (`+kubebuilder:resource:path={{.KindLower}}s`) must match RBAC markers and the sample, or
  controller-gen pluralizes the kind incorrectly.
- Regenerate manifests/deepcopy and the OLM bundle through Dagger, never by hand.
