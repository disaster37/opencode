# {{.AppName}}

{{.AppName}}

## Quickstart

```bash
make ci
```

`make ci` runs the full pipeline (lint, test with `-race`, build, vulnerability scan) through Dagger, so it behaves
identically on your machine and in CI.

## Run

```bash
go run ./cmd/{{.AppName}} --name Ada
# Hello, Ada!

APP_GREETING_PREFIX=Hi go run ./cmd/{{.AppName}} --name Ada
# Hi, Ada!
```

## Layout

```
cmd/{{.AppName}}/       thin entrypoint: load config, wire dependencies
internal/domain/        entities, repository interfaces, sentinel errors
internal/repository/    storage implementations (in-memory by default)
internal/service/       use cases and business rules
internal/handler/       inbound adapters (CLI; add HTTP/gRPC here)
internal/config/        configuration loading
.dagger/                Dagger pipeline (lint/test/build/vuln/release)
```

Dependencies point inward (`handler`/`repository` → `service` → `domain`); add `pkg/`, `api/`, `migrations/`,
`scripts/`, or `tests/` only when needed.

## Dagger functions

| Command | Description |
| --- | --- |
| `dagger call {{.AppName}} lint` | Run golangci-lint. |
| `dagger call {{.AppName}} test` | Run tests with `-race`. |
| `dagger call {{.AppName}} build` | Build binaries. |
| `dagger call {{.AppName}} vuln` | Run govulncheck. |
| `dagger call {{.AppName}} ci` | Lint + test + build + vuln. |
| `dagger call {{.AppName}} release` | Run GoReleaser (tag-driven). |

## License

{{.License}}
