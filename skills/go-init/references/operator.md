# Operator Archetype

The `operator` archetype scaffolds a Kubernetes operator with the
[operator-sdk](https://sdk.operatorframework.io/) **v4 layout** plus
[operator-sdk-extra](https://github.com/disaster37/operator-sdk-extra) **multiphase**
reconciler conventions. Dagger is the only build, test, lint and release entry
point — the generated `Makefile` is deleted after scaffolding.

CRD-only: there is no web UI. The default multiphase workload is a `Demo` CRD
that owns a `ConfigMap` and a `Deployment`.

## Why baseline + overlay

`operator-sdk init` / `create api` generate many files that must track the CLI
version: `PROJECT`, `go.mod`, `groupversion_info.go`, `zz_generated.deepcopy.go`,
`config/**`, `Dockerfile`, `hack/boilerplate.go.txt`. Those are **not**
templated — they are produced once by the pinned CLI and kept. The overlay
replaces only the files the team owns (`cmd/main.go`, the API types, the
controllers, the docs) and adds the Dagger module.

## Bootstrap sequence

The pinned `operator-sdk` CLI (and `controller-gen`, `kustomize`, `opm`) come
from Dagger, never from a global install. Run this **after** the Dagger module
exists (see below for ordering):

```bash
# 1. Scaffold the Dagger module first (see "Dagger module").

# install the Go SDK and create the module
dagger module install dagger.io/sdk/go
dagger module init go --name {{.AppName}} -y

# add the pinned operator-sdk module as a client of the module's scope, enable
# the `dag` global, then overwrite main.go with templates/dagger/operator/main.go
dagger module client add github.com/disaster37/dagger-library-go/operator-sdk@2.0.20 --sdk=go -y
# in dagger.toml, under [sdks.go.scopes.".dagger/modules/{{.AppName}}".settings]:
#   globalClient = true
dagger generate -y

# 2. Export the pinned CLIs, then generate the baseline in a temp dir.
dagger call {{.AppName}} --src . get-cli export --path ./bin
tmp=$(mktemp -d)
(cd "$tmp" && "$OLDPWD/bin/operator-sdk" init --domain {{.Domain}} --repo {{.ModulePath}} --plugins go/v4)
(cd "$tmp" && "$OLDPWD/bin/operator-sdk" create api \
    --group {{.Group}} --version {{.APIVersion}} --kind {{.Kind}} --resource --controller)

# 3. Merge the baseline WITHOUT clobbering .dagger/ or the overlay files.
#    rsync the baseline tree into the repo, then overlay the team templates.
rsync -a --ignore-existing "$tmp/" ./

# 4. Overlay the team files (templates/operator/**), which overwrite cmd/main.go
#    and the generated controller.
cp -r <skill>/templates/operator/. .

# 5. Delete the generated Makefile — Dagger replaces it.
rm -f Makefile

# 6. Regenerate manifests (stale after the overlay) and deepcopy, then tidy.
#    The overlay's types add spec.size/image/message + the multiphase status and
#    the controllers add RBAC markers, so the operator-sdk baseline
#    config/crd/bases/*.yaml and config/rbac/role.yaml must be regenerated.
./bin/controller-gen rbac:roleName={{.ProjectName}} \
    crd:generateEmbeddedObjectMeta=true webhook \
    paths=./... output:crd:artifacts:config=config/crd/bases
./bin/controller-gen object:headerFile=hack/boilerplate.go.txt paths=./...
go mod tidy
```

Notes:

- `--ignore-existing` keeps `.dagger/` and any overlay file already in place; the
  generated controller is intentionally overwritten in step 4.
- `hack/boilerplate.go.txt` must exist before `controller-gen object` runs; the
  baseline provides it.
- The two `controller-gen` commands mirror `GenerateManifests` in
  `dagger-library-go/operator-sdk/sdk.go` (`rbac:roleName=<projectName>`,
  `crd:generateEmbeddedObjectMeta=true webhook`, then
  `object:headerFile=hack/boilerplate.go.txt`). `rbac:roleName` must match the
  `PROJECT` `projectName` ({{.ProjectName}}) to avoid clashing with other operators.
  The embedded module also runs `crd clean-crd` between the two commands; a local
  bootstrap without `clean-crd` still produces a valid CRD.
- **`test` alone does not regenerate the manifests.** The first
  `dagger call {{.AppName}} --src . ci --version 0.0.0` regenerates the same
  manifests through `Release` → `GenerateManifests`, but `dagger call {{.AppName}}
  --src . test` runs envtest against whatever `config/crd/bases` and
  `config/rbac/role.yaml` are checked in — so the bootstrap must run the
  generation commands above once, after the overlay.
- `GenerateManifests` reads `PROJECT`; make sure the baseline `PROJECT` survives
  the merge.
- The generated CSV/bundle is stale until the first `dagger call … ci` / release;
  regenerate via the Dagger pipeline, never by hand.
- The overlay API package is named after the version only (`package {{.APIVersion}}`),
  matching the operator-sdk baseline `groupversion_info.go`; controllers import it
  under the `{{.GroupPackage}}v1` alias shown in the code.
- `{{.KindLower}}_types.go` carries `+kubebuilder:resource:path={{.KindLower}}s`
  so the CRD plural is `{{.KindLower}}s` (`demos`) and matches the RBAC markers and
  the sample; without it controller-gen pluralizes `{{.Kind}}` to `{{.KindLower}}es`
  (`demoes`), which breaks `kubectl get {{.KindLower}}s` and RBAC.

## Overlay file table

| Path | Source |
| --- | --- |
| `cmd/main.go` | **templated (overwrite)** |
| `api/{{.Group}}/{{.APIVersion}}/{{.KindLower}}_types.go` | **templated (overwrite)** |
| `api/{{.Group}}/{{.APIVersion}}/{{.KindLower}}_func.go` | **templated (new)** |
| `api/{{.Group}}/{{.APIVersion}}/groupversion_info.go` | baseline |
| `api/{{.Group}}/{{.APIVersion}}/zz_generated.deepcopy.go` | baseline/controller-gen |
| `internal/controller/common/controller.go` | **templated (new)** |
| `internal/controller/{{.Group}}/*.go` | **templated (overwrite/new)** |
| `config/**` | baseline (except the sample) |
| `config/samples/{{.Group}}_{{.APIVersion}}_{{.KindLower}}.yaml` | **templated (new)** |
| `PROJECT`, `go.mod`, `Dockerfile`, `hack/boilerplate.go.txt` | baseline |
| `bundle/**` | Dagger `Release` |
| `VERSION`, `.golangci.yml`, `.gitignore`, `.editorconfig` | **templated** |
| `.github/workflows/{ci,release}.yml` | **templated** |
| `README.md`, `CONTRIBUTING.md`, `AGENTS.md` | **templated** |

## Multiphase anatomy

operator-sdk-extra models a reconcile as an ordered list of **steps**, each
owning one operand kind. The CRD type opts in:

```go
type {{.Kind}}Status struct {
    multiphase.DefaultMultiPhaseObjectStatus `json:",inline"`
}

func (h *{{.Kind}}) GetStatus() object.MultiPhaseObjectStatus { return &h.Status }
```

The controller embeds `controller.Controller` plus both multiphase mixins and
delegates the whole reconcile loop:

```go
r.MultiPhaseReconciler.Reconcile(ctx, req, o, data, r, r.stepReconcilers...)
```

`Client()`/`Recorder()` are written explicitly to resolve the ambiguity between
the two embedded mixins.

Steps are adapted with the **package-level** helpers, not the promoted `.As()`
method:

```go
multiphase.As[*{{.GroupPackage}}v1.{{.Kind}}, *corev1.ConfigMap, client.Object](configMapStep)
multiphase.AsWithDiff[*{{.GroupPackage}}v1.{{.Kind}}, *appsv1.Deployment, client.Object](deploymentStep)
```

Calling the promoted `configMapStep.As[client.Object]()` resolves the receiver to
the *embedded* `DefaultMultiPhaseStepReconcilerAction`, whose `Read` panics with
"You need implement it" — the override is lost. The package-level `multiphase.As`
type-asserts the concrete reconciler and, when it is a custom wrapper, falls back
to an adapter that preserves the overridden `Read`.

### Finalizer

Each controller declares `shared.FinalizerName = "{{.Group}}.{{.Domain}}/finalizer"`.
The multiphase reconciler adds it, runs the delete path step-by-step, and removes
it — do not hand-roll finalizer logic.

### Read: current + expected

Each step implements `Read`, listing the operands by the shared instance label,
adding the current objects, then building the **expected** objects and setting
them:

```go
read = multiphase.NewMultiPhaseRead[*corev1.ConfigMap]()
for i := range cmList.Items { read.AddCurrentObject(&cmList.Items[i]) }
expected := newConfigMapBuilder(o)
common.InjectTypeMeta(r.Client().Scheme(), expected)
read.SetExpectedObjects([]*corev1.ConfigMap{expected})
```

`InjectTypeMeta` is a safety net: Server-Side Apply rejects patches without
`apiVersion`/`kind`, so it fills them from the scheme if a builder forgot. The
sample builders already set `TypeMeta` explicitly, and the helper leaves objects
with a non-empty kind untouched.

### SSA FieldManager

Every step is created with the shared `common.FieldManager`. It is the SSA field
owner; changing it after release orphans every field applied under the old name.

### Conditions and phases

Each step declares a `shared.ConditionName` and `shared.PhaseName`
(`ConfigMapReady`/`ConfigMap`, `DeploymentReady`/`Deployment`). The controller
adds `controller.ReadyCondition` via `NewMultiPhaseReconcilerAction`. The CRD
print columns surface `Phase`, `Error` (`.status.isOnError`) and `Ready`.

### Owns and rate limiter

`SetupWithManager` uses `For(...).Owns(...)` for each operand kind so owner-reference
changes trigger reconciles, and installs
`controller.DefaultControllerRateLimiter[reconcile.Request]()` — a less-aggressive
requeue than the controller-runtime default.

## Envtest

Controller tests use `test.EnvTestSuite` from operator-sdk-extra. The suite
starts envtest, builds a scheme from `SchemeRegistrations`, and installs the
controller with `ControllerSetupFuncs`. Tests use `test.NewTestCase[T]` with
create/update/delete steps.

envtest has **no kubelet** and no operand controllers, so the `Ready` condition
never becomes `True`. Tests wait for the reason to leave `Initialize`:

```go
cond := condition.FindStatusCondition(cr.Status.Conditions, controller.ReadyCondition.String())
return cond != nil && cond.Reason != "Initialize"
```

## Dagger module

The module binds the pinned `dagger-library-go/operator-sdk@2.0.20` module **client** (registered with
`dagger module client add … --sdk=go`) and exposes:

| Function | Purpose |
| --- | --- |
| `GetCli` | Export the pinned `operator-sdk`/`controller-gen`/`kustomize`/`opm` CLIs. |
| `Test` | envtest with `WithKubeversion`. |
| `CI` | `Release` with `WithPublish: false` — generate, format, lint, vuln, envtest, build. |
| `Release` | `Release` with `WithPublish: true` — publish operator, bundle and catalog images. |

Pins: `sdkVersion=v1.39.2`, `kubeVersion=1.36.0`, `controllerGenVersion=v0.18.0`,
`kustomizeVersion=v5.4.3`, `cleanCrdVersion=v0.1.9`, `opmVersion=v1.48.0`.

`GetCli` wraps the generated `SDK().GetCLI()` — **capital `CLI`** (the source function is `GetCLi`, but the generated
module-client method is spelled `GetCLI`; verified with `dagger generate` against CLI v1.0.0-beta.30) — and the stable
user-facing command is `dagger call {{.AppName}} --src . get-cli export --path ./bin`.
The constructor takes `src *core.Directory`, so `--src .` belongs to the
module/constructor, **before** the function path — not after it. There is no
`dagger-module.toml` overlay to merge: the dependency is a module client recorded in
`dagger.toml`, and the scope sets `globalClient = true` so `dag.OperatorSDK(...)`
resolves. Flag placement can vary slightly by Dagger CLI version; verify with
`dagger call --help`.

### OLM release vs default CI

The embedded module exposes `test-olm-operator`, `install-olm-operator`,
`run-operator` and the bundle/catalog helpers, but the default `CI` does **not**
run OLM e2e. Add a dedicated job if you need it — it starts a real cluster and is
slower and flakier than envtest.

## Pitfalls

- **Generated CSV/bundle stale** — regenerate through Dagger, not by hand.
- **CRD pluralization** — RBAC markers must use the correct plural (`{{.KindLower}}s`).
- **`PROJECT` required** — `GenerateManifests` reads it; do not drop it in the merge.
- **`hack/boilerplate.go.txt`** — required by `controller-gen object`.
- **envtest assets** — provided by the Dagger test container for the pinned
  `kubeVersion`; a local run needs `setup-envtest`.
- **operator-sdk CLI version** — always sourced from `get-cli`; a global install
  may be a different major and emit an incompatible layout.
- **`GetCli` spelling** — the module source function is `GetCLi`, but the generated
  module-client method on the `SDK()` sub-object is `GetCLI` (capital `CLI`). The
  CLI command is `get-cli`. Verified by generating the client with CLI
  v1.0.0-beta.30; do not hand-write `GetCLi` in the template.
- **Namespace/capability detection** — intentionally omitted; add it explicitly
  if your operator needs to vary its steps by cluster capabilities.
