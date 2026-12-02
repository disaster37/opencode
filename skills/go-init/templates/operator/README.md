# {{.AppName}}

A Kubernetes operator for the `{{.Kind}}` custom resource, built on the
[operator-sdk](https://sdk.operatorframework.io/) v4 layout and the
[operator-sdk-extra](https://github.com/disaster37/operator-sdk-extra) multiphase
reconciler. Every build, test, lint and release step runs through **Dagger** —
there is no Makefile.

## Prerequisites

- [Dagger](https://docs.dagger.io/) CLI (`v1.0.0-beta.30` or newer).
- Go `{{.GoVersion}}`.
- A Kubernetes cluster (`kubectl`) for manual deploys; `envtest` runs in Dagger
  for tests, no cluster required.

## Architecture

```
{{.Kind}} (CRD)
   │
   ▼
internal/controller/{{.Group}}/  ── operator-sdk-extra multiphase reconciler
   ├── configmap_reconciler.go   ── step 1: ConfigMap (message)
   └── deployment_reconciler.go  ── step 2: Deployment (operand)
```

The reconciler is entirely declarative: each step builds the **expected** object
and reads the **current** one, and operator-sdk-extra diffs and applies the
result with Server-Side Apply under a stable `FieldManager`.

## Bootstrap the operator-sdk baseline

The generator files (`PROJECT`, `go.mod`, `groupversion_info.go`,
`zz_generated.deepcopy.go`, `config/**`) come from `operator-sdk init` /
`create api`, not from templates. Acquire the pinned CLI from Dagger:

```bash
dagger call {{.AppName}} --src . get-cli export --path ./bin
./bin/operator-sdk init --domain {{.Domain}} --repo {{.ModulePath}} --plugins go/v4
./bin/operator-sdk create api --group {{.Group}} --version {{.APIVersion}} --kind {{.Kind}} --resource --controller
```

> Run both generator commands in a **temp directory**, merge the baseline in without clobbering `.dagger/`,
> `dagger.toml`, or `dagger.lock`, then overlay this template and regenerate the manifests. The overlay changes
> `spec.size`/`spec.image`/`spec.message`, the embedded status, and the RBAC markers, so the baseline CRDs and
> `config/rbac/role.yaml` are stale — regenerate them before running `test`:

```bash
rm -f Makefile
./bin/controller-gen rbac:roleName={{.ProjectName}} \
  crd:generateEmbeddedObjectMeta=true webhook \
  paths=./... output:crd:artifacts:config=config/crd/bases
./bin/controller-gen object:headerFile=hack/boilerplate.go.txt paths=./...
```

> `dagger call {{.AppName}} --src . test` starts envtest against the **checked-in**
> `config/crd/bases/*.yaml` and `config/rbac/role.yaml`, so these commands must run once during bootstrap.
> (`dagger call {{.AppName}} --src . ci --version 0.0.0` regenerates the same manifests afterwards.) See
> `references/operator.md` in the go-init skill for the exact merge sequence.

## Dagger commands

| Command | Description |
| --- | --- |
| `dagger call {{.AppName}} --src . get-cli export --path ./bin` | Export the pinned `operator-sdk`/`controller-gen`/`kustomize`/`opm` CLIs. |
| `dagger call {{.AppName}} --src . test` | Run envtest with the pinned Kubernetes version. |
| `dagger call {{.AppName}} --src . ci --version 0.0.0` | Generate manifests, format, lint, vuln, envtest, build. |
| `dagger call {{.AppName}} --src . release --version vX.Y.Z …` | Publish operator, bundle and catalog images (tag only). |

`--src` is a constructor argument, so it goes **before** the function name. Flag
placement can vary slightly by Dagger CLI version; verify with `dagger call --help`.

## Sample

```bash
kubectl apply -f config/samples/{{.Group}}_{{.APIVersion}}_{{.KindLower}}.yaml
kubectl get {{.KindLower}}s -o wide
```

## Tests

Controller tests run against `envtest` inside Dagger. envtest has no kubelet or
operand controllers, so the tests wait for the `Ready` condition to leave the
`Initialize` reason rather than for it to become `True`.

## License

{{.License}}
