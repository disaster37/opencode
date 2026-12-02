# AGENTS.md

## Before finishing any task

Run the full pipeline and make sure it passes:

```bash
dagger call {{.AppName}} --src . ci --version 0.0.0
```

Do **not** add or use a Makefile. Dagger is the only build, test, lint and
release entry point.

## Conventions

- The pinned `operator-sdk` CLI comes from Dagger:
  `dagger call {{.AppName}} --src . get-cli export --path ./bin`.
- Use the operator-sdk-extra **multiphase** reconciler
  (`internal/controller/{{.Group}}/`), not a hand-rolled reconcile loop.
- Keep the Server-Side Apply `FieldManager` (`common.FieldManager`) stable.
- Run controller tests with `envtest` through Dagger; there is no kubelet, so
  wait for the `Ready` condition to leave the `Initialize` reason.
- Follow the CRD and layout rules in `CONTRIBUTING.md`.
