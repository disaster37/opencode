package {{.DaggerPackageName}}

import (
	"context"

	"dagger.io/dagger/core"
)

// {{.DaggerModuleName}} is the Dagger module for this repository. Every build,
// test, lint, and release step runs through it so local and CI results match.
// The UI (web/) is generated and copied into internal/web/static before every
// Go build that embeds it.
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

const (
	goVersion   = "{{.GoVersion}}"
	nodeVersion = "22"
	// nodeImage is the toolchain for the Nuxt UI build.
	nodeImage = "node:" + nodeVersion + "-alpine"
	// lintImage pins golangci-lint. Pinned to a v2 tag; bump deliberately.
	lintImage = "golangci/golangci-lint:v2.12.2"
	// goreleaserVersion is the pinned GoReleaser used by Release.
	goreleaserVersion = "v2.18.2"
)

// goBase returns the Go toolchain container with the source mounted and the
// module cache persisted across runs.
func (m *{{.DaggerModuleName}}) goBase(src *core.Directory) *core.Container {
	return core.NewContainer().
		From("golang:"+goVersion).
		WithDirectory("/src", src).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod"))
}

// uiBase returns the Node container with the web/ source mounted, dependencies
// installed, and an npm cache. It is the shared base for lint/test/build of
// the frontend.
func (m *{{.DaggerModuleName}}) uiBase() *core.Container {
	return core.NewContainer().
		From(nodeImage).
		WithDirectory("/src/web", m.Source.Directory("web")).
		WithWorkdir("/src/web").
		WithMountedCache("/src/web/node_modules", core.NewCacheVolume("npm")).
		WithExec([]string{"sh", "-c", "if [ -f package-lock.json ]; then npm ci; else npm install; fi"})
}

// uiBuild generates the SPA and copies it into /src/internal/web/static (the
// copy script creates that directory). The returned container holds the built
// assets at /src/internal/web/static.
func (m *{{.DaggerModuleName}}) uiBuild() *core.Container {
	return m.uiBase().
		WithExec([]string{"npm", "run", "build"})
}

// sourceWithUI returns the source with internal/web/static populated from the
// UI build, so the Go embed directive picks up the real assets.
//
// NOTE: the path is /src/internal/web/static — the copy script runs from
// /src/web and writes ../internal/web/static, i.e. /src/internal/web/static.
func (m *{{.DaggerModuleName}}) sourceWithUI() *core.Directory {
	return m.Source.WithDirectory(
		"internal/web/static",
		m.uiBuild().Directory("/src/internal/web/static"),
	)
}

// Lint runs golangci-lint and ESLint.
func (m *{{.DaggerModuleName}}) Lint(ctx context.Context) (string, error) {
	goOut, err := core.NewContainer().
		From(lintImage).
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithExec([]string{"golangci-lint", "run", "./..."}).
		Stdout(ctx)
	if err != nil {
		return goOut, err
	}
	uiOut, err := m.uiBase().
		WithExec([]string{"npm", "run", "lint"}).
		Stdout(ctx)
	if err != nil {
		return uiOut, err
	}
	return goOut + uiOut, nil
}

// FrontendTest runs the frontend typecheck and unit tests.
func (m *{{.DaggerModuleName}}) FrontendTest(ctx context.Context) (string, error) {
	return m.uiBase().
		WithExec([]string{"npm", "run", "typecheck"}).
		WithExec([]string{"npm", "run", "test"}).
		Stdout(ctx)
}

// Test runs the Go test suite with the race detector. The checked-in
// placeholder internal/web/static/index.html satisfies the embed directive.
func (m *{{.DaggerModuleName}}) Test(ctx context.Context) (string, error) {
	return m.goBase(m.Source).
		WithExec([]string{"go", "test", "-race", "-cover", "./..."}).
		Stdout(ctx)
}

// Build compiles all packages with the generated UI embedded.
func (m *{{.DaggerModuleName}}) Build(ctx context.Context) (string, error) {
	return m.goBase(m.sourceWithUI()).
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-trimpath", "./..."}).
		Stdout(ctx)
}

// Vuln runs govulncheck.
func (m *{{.DaggerModuleName}}) Vuln(ctx context.Context) (string, error) {
	return m.goBase(m.Source).
		WithExec([]string{"go", "install", "golang.org/x/vuln/cmd/govulncheck@latest"}).
		WithExec([]string{"govulncheck", "./..."}).
		Stdout(ctx)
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

// Release builds the UI and runs GoReleaser. The goreleaser `before` hooks run
// `npm ci`/`npm run build` themselves, so the release container needs Node,
// Go, git, and ca-certificates. A GitHub token is required.
//
// NOTE: GoReleaser needs the full git history (tags) and a clean checkout, so
// this must run against a real clone with .git/ present, on a tag.
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, githubToken *core.Secret) (string, error) {
	// Build a Go container that has goreleaser installed, then graft its Go
	// toolchain and goreleaser binary into a Node container so the before
	// hooks (npm) and the Go build both work.
	goToolchain := core.NewContainer().
		From("golang:" + goVersion + "-bookworm").
		WithExec([]string{"go", "install", "github.com/goreleaser/goreleaser/v2@" + goreleaserVersion})

	return core.NewContainer().
		From("node:"+nodeVersion+"-bookworm").
		WithExec([]string{"apt-get", "update"}).
		WithExec([]string{"apt-get", "install", "-y", "--no-install-recommends", "ca-certificates", "git"}).
		WithDirectory("/usr/local/go", goToolchain.Directory("/usr/local/go")).
		WithFile("/usr/local/bin/goreleaser", goToolchain.File("/go/bin/goreleaser")).
		WithEnvVariable("PATH", "/usr/local/go/bin:/usr/local/bin:/usr/local/sbin:/usr/sbin:/usr/bin:/sbin:/bin").
		WithEnvVariable("GOPATH", "/go").
		WithDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithMountedCache("/go/pkg/mod", core.NewCacheVolume("gomod")).
		WithMountedCache("/root/.cache/go-build", core.NewCacheVolume("gobuild")).
		WithMountedCache("/src/web/node_modules", core.NewCacheVolume("npm")).
		WithSecretVariable("GITHUB_TOKEN", githubToken).
		WithExec([]string{"goreleaser", "release", "--clean"}).
		Stdout(ctx)
}
