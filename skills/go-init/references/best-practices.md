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
| `internal/config/` | Load all process configuration in one place. |

- **Dependency rule:** `handler → service → domain ← repository`. The domain owns the interfaces
  (`GreetingRepository`) and imports no framework or application package.
- `cmd/` is **wiring only**; put logic in `internal/`.
- `internal/` is not importable outside the module, which keeps the public surface intentional.
- Name packages for what they provide (`internal/server`, `internal/config`), not for what they are (`internal/utils`).
- `pkg/` is for code genuinely imported by other modules. When unsure, keep it in `internal/`.
- `api/`, `migrations/`, `scripts/`, and `tests/integration/` are added **when needed**, not by default.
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
| HTTP server | `github.com/cloudwego/hertz` | High-performance HTTP framework. |
| CLI | `github.com/urfave/cli/v2` | Command/flag parsing with a clean API. |
| Testing assertions | `github.com/stretchr/testify` | Where it adds value. |

Prefer these over hand-rolled equivalents, and prefer the standard library over all of them when it is sufficient.
