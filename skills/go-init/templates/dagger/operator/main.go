package {{.DaggerPackageName}}

import (
	"context"

	"dagger.io/dagger/core"

	operatorsdk "dagger/{{.AppName}}/internal/dagger/clients/operator-sdk"
)

const (
	kubeVersion          = "1.36.0"
	sdkVersion           = "v1.39.2"
	controllerGenVersion = "v0.18.0"
	kustomizeVersion     = "v5.4.3"
	cleanCrdVersion      = "v0.1.9"
	opmVersion           = "v1.48.0"
	registry             = "{{.Registry}}"
	repository           = "{{.Repository}}"
	projectName          = "{{.ProjectName}}"
)

// {{.DaggerModuleName}} is the Dagger module for this operator. Every build,
// test, lint and release step runs through it, and the operator-sdk CLI is
// pinned by the operator-sdk module client.
type {{.DaggerModuleName}} struct {
	// +private
	Src *core.Directory
}

// New wires the source. The pinned dagger-library-go/operator-sdk module is
// bound through the global `dag`, which resolves because this module's scope
// sets `globalClient = true` in dagger.toml.
func New(src *core.Directory) *{{.DaggerModuleName}} {
	return &{{.DaggerModuleName}}{Src: src}
}

// operator returns the pinned operator-sdk object with this repo's source.
func (m *{{.DaggerModuleName}}) operator() *operatorsdk.OperatorSDK {
	return dag.OperatorSDK(
		m.Src.WithoutDirectory(".dagger"),
		projectName,
		operatorsdk.OperatorSDKOpts{
			SDKVersion:           sdkVersion,
			OpmVersion:           opmVersion,
			ControllerGenVersion: controllerGenVersion,
			CleanCrdVersion:      cleanCrdVersion,
			KustomizeVersion:     kustomizeVersion,
		},
	)
}

// GetCli exports the pinned operator-sdk CLI and friends so the baseline can be
// bootstrapped locally: `dagger call {{.AppName}} --src . get-cli export --path ./bin`.
func (m *{{.DaggerModuleName}}) GetCli(ctx context.Context) *core.Directory {
	return m.operator().SDK().GetCLI()
}

// Test runs envtest with the pinned Kubernetes version.
func (m *{{.DaggerModuleName}}) Test(ctx context.Context, short, shuffle bool, run, skip string, withGotestsum bool, path string) *core.File {
	return m.operator().Golang().Test(operatorsdk.OperatorSDKGolangTestOpts{
		Short:           short,
		Shuffle:         shuffle,
		Run:             run,
		Skip:            skip,
		WithGotestsum:   withGotestsum,
		Path:            path,
		WithKubeversion: kubeVersion,
	})
}

// CI runs generate manifests, formatting, lint, vuln, envtest and build, then
// returns the regenerated source. It does not publish anything.
func (m *{{.DaggerModuleName}}) CI(ctx context.Context, version string) *core.Directory {
	rel := m.operator().Release(version, registry, repository, operatorsdk.OperatorSDKReleaseOpts{
		Channels:    "alpha",
		KubeVersion: kubeVersion,
		WithTest:    true,
	})
	return rel.GetSource()
}

// Release publishes the operator, bundle and catalog images. It must only run
// on a tag.
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, version string, registryUsername, registryPassword *core.Secret) (*core.Directory, error) {
	username, err := registryUsername.Plaintext(ctx)
	if err != nil {
		return nil, err
	}
	rel := m.operator().Release(version, registry, repository, operatorsdk.OperatorSDKReleaseOpts{
		Channels:         "stable",
		KubeVersion:      kubeVersion,
		WithTest:         true,
		WithPublish:      true,
		RegistryUsername: username,
		RegistryPassword: registryPassword,
	})
	return rel.GetSource(), nil
}
