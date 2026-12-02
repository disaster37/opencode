package main

import (
	"context"

	"dagger/{{.AppName}}/internal/dagger"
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
// pinned by the embedded operator-sdk dependency.
type {{.DaggerModuleName}} struct {
	// +private
	Src *dagger.Directory
	// +private
	*dagger.OperatorSDK
}

// New wires the source and the pinned dagger-library-go/operator-sdk module.
//
// The constructor signature must be reconciled against `dagger generate`: the
// generated binding for github.com/disaster37/dagger-library-go/operator-sdk@3.0.0
// returns *dagger.OperatorSDK (no error) from dag.OperatorSDK, so no error is
// handled here. If a future module version returns (…, error), adapt this
// function accordingly.
func New(src *dagger.Directory) *{{.DaggerModuleName}} {
	return &{{.DaggerModuleName}}{
		Src: src,
		OperatorSDK: dag.OperatorSDK(
			src.WithoutDirectory(".dagger"),
			projectName,
			dagger.OperatorSDKOpts{
				SDKVersion:           sdkVersion,
				OpmVersion:           opmVersion,
				ControllerGenVersion: controllerGenVersion,
				CleanCrdVersion:      cleanCrdVersion,
				KustomizeVersion:     kustomizeVersion,
			},
		),
	}
}

// GetCli exports the pinned operator-sdk CLI and friends so the baseline can be
// bootstrapped locally: `dagger call {{.AppName}} --src . get-cli export --path ./bin`.
func (m *{{.DaggerModuleName}}) GetCli(ctx context.Context) *dagger.Directory {
	return m.SDK().GetCli()
}

// Test runs envtest with the pinned Kubernetes version.
func (m *{{.DaggerModuleName}}) Test(ctx context.Context, short, shuffle bool, run, skip string, withGotestsum bool, path string) *dagger.File {
	return m.Golang().Test(dagger.OperatorSDKGolangTestOpts{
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
func (m *{{.DaggerModuleName}}) CI(ctx context.Context, version string) *dagger.Directory {
	m.OperatorSDK = m.OperatorSDK.Release(version, registry, repository, dagger.OperatorSDKReleaseOpts{
		Channels:    "alpha",
		KubeVersion: kubeVersion,
		WithTest:    true,
	})
	return m.OperatorSDK.GetSource()
}

// Release publishes the operator, bundle and catalog images. It must only run
// on a tag.
func (m *{{.DaggerModuleName}}) Release(ctx context.Context, version string, registryUsername *dagger.Secret, registryPassword *dagger.Secret) (*dagger.Directory, error) {
	username, err := registryUsername.Plaintext(ctx)
	if err != nil {
		return nil, err
	}
	m.OperatorSDK = m.OperatorSDK.Release(version, registry, repository, dagger.OperatorSDKReleaseOpts{
		Channels:         "stable",
		KubeVersion:      kubeVersion,
		WithTest:         true,
		WithPublish:      true,
		RegistryUsername: username,
		RegistryPassword: registryPassword,
	})
	return m.OperatorSDK.GetSource(), nil
}
