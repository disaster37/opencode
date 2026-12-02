package {{.DaggerPackageName}}

import (
	"context"

	"dagger.io/dagger/core"

	golangclient "dagger/{{.AppName}}/internal/dagger/clients/golang"
)

// {{.DaggerModuleName}} is the Dagger module for this repository. Every build,
// test, lint, and release step runs through it so local and CI results match.
//
// This module is a thin composition layer: the Go toolchain, caches, private
// module support, golangci-lint, govulncheck, and gofumpt all come from the
// github.com/disaster37/dagger-library-go/golang module client (see SKILL.md,
// "Dagger module selection policy").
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

// golang returns the golang library module bound to this repository's source.
// The library resolves the toolchain from go.mod and provides lint, test, vuln,
// and build.
func (m *{{.DaggerModuleName}}) golang() *golangclient.Golang {
	return dag.Golang(m.Source)
}

// Lint runs golangci-lint through the golang library.
func (m *{{.DaggerModuleName}}) Lint(ctx context.Context) (string, error) {
	return m.golang().Lint(ctx)
}

// Test runs the test suite with the race detector on the library's toolchain
// container. The library's Test function does not enable -race, so run it
// directly here against the same container (which already has the source,
// caches, and private-module support).
func (m *{{.DaggerModuleName}}) Test(ctx context.Context) (string, error) {
	return m.golang().Container().
		WithExec([]string{"go", "test", "-race", "-cover", "./..."}).
		Stdout(ctx)
}

// Build compiles all packages on the library's toolchain container.
func (m *{{.DaggerModuleName}}) Build(ctx context.Context) (string, error) {
	return m.golang().Container().
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-trimpath", "./..."}).
		Stdout(ctx)
}

// Vuln runs govulncheck through the golang library.
func (m *{{.DaggerModuleName}}) Vuln(ctx context.Context) (string, error) {
	return m.golang().Vulncheck(ctx)
}

// Ci runs the full pipeline, fail-fast: lint → test → build → vuln.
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
//
// The daggerverse module github.com/goreleaser/goreleaser@v2.10.2 was evaluated
// first; its `run(context, args)` takes no secret/token input, so it cannot
// inject GITHUB_TOKEN securely. This thin wrapper exists only to bridge that
// gap (see references/dagger-pipeline.md → "GoReleaser token gap").
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, githubToken *core.Secret) (string, error) {
	return core.NewContainer().
		From("goreleaser/goreleaser:v2.18.2").
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithMountedCache("/root/.cache/go-build", core.NewCacheVolume("gobuild")).
		WithSecretVariable("GITHUB_TOKEN", githubToken).
		WithExec([]string{"goreleaser", "release", "--clean"}).
		Stdout(ctx)
}
