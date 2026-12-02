package {{.DaggerPackageName}}

import (
	"context"

	"dagger.io/dagger/core"
)

// {{.DaggerModuleName}} is the Dagger module for this repository. Every build,
// test, lint, and release step runs through it so local and CI results match.
type {{.DaggerModuleName}} struct {
	// +private
	Source *core.Directory
}

// New is the module constructor. Dagger auto-populates the workspace.
func New(
	// The project source, auto-populated by Dagger.
	ws *core.Workspace,
) *{{.DaggerModuleName}} {
	return &{{.DaggerModuleName}}{Source: ws.Directory("/")}
}

const goVersion = "{{.GoVersion}}"

// base returns the Go toolchain container with the source mounted.
func (m *{{.DaggerModuleName}}) base() *core.Container {
	return core.NewContainer().
		From("golang:"+goVersion).
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod"))
}

// Lint runs golangci-lint.
func (m *{{.DaggerModuleName}}) Lint(ctx context.Context) (string, error) {
	return core.NewContainer().
		From("golangci/golangci-lint:latest").
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithExec([]string{"golangci-lint", "run", "./..."}).
		Stdout(ctx)
}

// Test runs the test suite with the race detector.
func (m *{{.DaggerModuleName}}) Test(ctx context.Context) (string, error) {
	return m.base().
		WithExec([]string{"go", "test", "-race", "-cover", "./..."}).
		Stdout(ctx)
}

// Build compiles all packages.
func (m *{{.DaggerModuleName}}) Build(ctx context.Context) (string, error) {
	return m.base().
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-trimpath", "./..."}).
		Stdout(ctx)
}

// Vuln runs govulncheck.
func (m *{{.DaggerModuleName}}) Vuln(ctx context.Context) (string, error) {
	return m.base().
		WithExec([]string{"go", "install", "golang.org/x/vuln/cmd/govulncheck@latest"}).
		WithExec([]string{"govulncheck", "./..."}).
		Stdout(ctx)
}

// Ci runs the full pipeline: lint, test, build, vuln.
func (m *{{.DaggerModuleName}}) Ci(ctx context.Context) (string, error) {
	for _, step := range []func(context.Context) (string, error){
		m.Lint, m.Test, m.Build, m.Vuln,
	} {
		out, err := step(ctx)
		if err != nil {
			return out, err
		}
	}
	return "ci: ok", nil
}

// Release runs GoReleaser inside a container. Tag-driven; requires a GitHub token.
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, githubToken *core.Secret) (string, error) {
	return core.NewContainer().
		From("goreleaser/goreleaser:latest").
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithMountedCache("/root/.cache/go-build", core.NewCacheVolume("gobuild")).
		WithSecretVariable("GITHUB_TOKEN", githubToken).
		WithExec([]string{"goreleaser", "release", "--clean"}).
		Stdout(ctx)
}
