# {{.AppName}}

{{.AppName}}

## Quickstart

```bash
make ci
```

`make ci` runs the full pipeline (lint, test with `-race`, build, vulnerability scan) through Dagger, so it behaves
identically on your machine and in CI.

## Layout

```
cmd/{{.AppName}}/   thin entrypoint
internal/           application packages
dagger/             Dagger pipeline (lint/test/build/vuln/release)
```

## Dagger functions

| Command | Description |
| --- | --- |
| `dagger call {{.DaggerModuleName}} lint` | Run golangci-lint. |
| `dagger call {{.DaggerModuleName}} test` | Run tests with `-race`. |
| `dagger call {{.DaggerModuleName}} build` | Build binaries. |
| `dagger call {{.DaggerModuleName}} vuln` | Run govulncheck. |
| `dagger call {{.DaggerModuleName}} ci` | Lint + test + build + vuln. |
| `dagger call {{.DaggerModuleName}} release` | Run GoReleaser (tag-driven). |

## License

{{.License}}
