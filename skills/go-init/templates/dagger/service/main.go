package {{.DaggerPackageName}}

import (
	"context"

	"dagger.io/dagger/core"

	golangclient "dagger/{{.AppName}}/internal/dagger/clients/golang"
	nodejsclient "dagger/{{.AppName}}/internal/dagger/clients/nodejs"
)

// {{.DaggerModuleName}} is the Dagger module for this repository. Every build,
// test, lint, and release step runs through it so local and CI results match.
// The UI (web/) is generated and copied into internal/web/static before every
// Go build that embeds it.
//
// This module is a thin composition layer: the Go toolchain comes from
// github.com/disaster37/dagger-library-go/golang, and the Nuxt build comes from
// github.com/Dudesons/daggerverse/nodejs (see SKILL.md, "Dagger module
// selection policy").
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
func (m *{{.DaggerModuleName}}) golang() *golangclient.Golang {
	return dag.Golang(m.Source)
}

// ui returns the nodejs library module with web/ installed. WithVersion sets
// the base container (the object is unconfigured until then, so it must come
// first), and the source is persisted (not mounted) so build output written by
// `run` can be read back with directory(). WithNpm must precede Install.
func (m *{{.DaggerModuleName}}) ui() *nodejsclient.Nodejs {
	return dag.Nodejs().
		WithVersion("22").
		WithSource(m.Source.Directory("web"), nodejsclient.NodejsWithSourceOpts{Persisted: true}).
		WithNpm().
		Install()
}

// uiBuild generates the SPA and returns .output/public. The local module
// injects it into internal/web/static, so the copy script is not needed here.
func (m *{{.DaggerModuleName}}) uiBuild() *core.Directory {
	return m.ui().
		Run([]string{"build:nuxt"}, false).
		Directory(nodejsclient.NodejsDirectoryOpts{Path: ".output/public"})
}

// sourceWithUI returns the source with internal/web/static populated from the
// UI build, so the Go embed directive picks up the real assets.
func (m *{{.DaggerModuleName}}) sourceWithUI() *core.Directory {
	return m.Source.WithDirectory("internal/web/static", m.uiBuild())
}

// Lint runs golangci-lint and ESLint.
func (m *{{.DaggerModuleName}}) Lint(ctx context.Context) (string, error) {
	goOut, err := m.golang().Lint(ctx)
	if err != nil {
		return goOut, err
	}
	uiOut, err := m.ui().Lint().Do(ctx)
	if err != nil {
		return uiOut, err
	}
	return goOut + uiOut, nil
}

// FrontendTest runs the frontend typecheck and unit tests through the nodejs
// library.
func (m *{{.DaggerModuleName}}) FrontendTest(ctx context.Context) (string, error) {
	return m.ui().
		Run([]string{"typecheck"}, false).
		Test().
		Do(ctx)
}

// Test runs the Go test suite with the race detector on the golang library's
// toolchain container. The checked-in placeholder internal/web/static/index.html
// satisfies the embed directive, so no UI build is needed.
func (m *{{.DaggerModuleName}}) Test(ctx context.Context) (string, error) {
	return m.golang().Container().
		WithExec([]string{"go", "test", "-race", "-cover", "./..."}).
		Stdout(ctx)
}

// Build compiles all packages with the generated UI embedded. The golang
// client has no WithSource in the pinned version, so the source-with-UI is
// mounted over the container's workdir (/src) directly.
func (m *{{.DaggerModuleName}}) Build(ctx context.Context) (string, error) {
	return m.golang().Container().
		WithDirectory("/src", m.sourceWithUI()).
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-trimpath", "./..."}).
		Stdout(ctx)
}

// Vuln runs govulncheck through the golang library.
func (m *{{.DaggerModuleName}}) Vuln(ctx context.Context) (string, error) {
	return m.golang().Vulncheck(ctx)
}

// Ci runs the full pipeline, fail-fast: lint → frontend-test → test → build → vuln.
func (m *{{.DaggerModuleName}}) Ci(ctx context.Context) (string, error) {
	for _, step := range []func(context.Context) (string, error){
		m.Lint, m.FrontendTest, m.Test, m.Build, m.Vuln,
	} {
		out, err := step(ctx)
		if err != nil {
			return out, err
		}
	}
	return "ci: ok", nil
}

// Release builds the UI, injects it into internal/web/static, then runs
// GoReleaser against the Go-only source. Tag-driven; requires a GitHub token.
//
// The daggerverse module github.com/goreleaser/goreleaser@v2.10.2 was evaluated
// first; its `run(context, args)` takes no secret/token input, so it cannot
// inject GITHUB_TOKEN securely. This thin wrapper exists only to bridge that
// gap (see references/dagger-pipeline.md → "GoReleaser token gap").
//
// The UI is injected by sourceWithUI() before GoReleaser runs, so this
// container needs no Node toolchain and .goreleaser.yml has no npm before-hooks.
// GoReleaser needs the full git history (tags) and a clean checkout, so this
// must run against a real clone with .git/ present, on a tag.
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, githubToken *core.Secret) (string, error) {
	return core.NewContainer().
		From("goreleaser/goreleaser:v2.18.2").
		WithDirectory("/src", m.sourceWithUI()).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithMountedCache("/root/.cache/go-build", core.NewCacheVolume("gobuild")).
		WithSecretVariable("GITHUB_TOKEN", githubToken).
		WithExec([]string{"goreleaser", "release", "--clean"}).
		Stdout(ctx)
}
