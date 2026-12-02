# {{.AppName}}

{{.AppName}}

## Quickstart

```bash
make ci
```

`make ci` runs the full pipeline (lint, test with `-race`, build, vulnerability scan) through Dagger, so it behaves
identically on your machine and in CI.

## Usage

```go
import "{{.ModulePath}}"

fmt.Println({{.PackageName}}.Version)
```

The module root is the stable public API (`package {{.PackageName}}`); implementation details live under `internal/`.

## Layout

```text
{{.PackageName}}.go       public API (stable import path)
internal/domain/          entities, repository interfaces, sentinel errors
internal/repository/      storage implementations (in-memory by default)
internal/service/         use cases and business rules
.dagger/                  Dagger pipeline (lint/test/build/vuln/release)
```

Dependencies point inward: `service` → `domain` ← `repository`.

> The default release automation (GoReleaser and `release.yml`) targets a binary. Adapt or remove it for a library.

## Dagger functions

| Command | Description |
| --- | --- |
| `dagger call {{.AppName}} lint` | Run golangci-lint. |
| `dagger call {{.AppName}} test` | Run tests with `-race`. |
| `dagger call {{.AppName}} build` | Build all packages. |
| `dagger call {{.AppName}} vuln` | Run govulncheck. |
| `dagger call {{.AppName}} ci` | Lint + test + build + vuln. |
| `dagger call {{.AppName}} release` | Release (binary-oriented; adapt for a library). |

## License

{{.License}}
