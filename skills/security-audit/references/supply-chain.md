# Supply Chain, CI/IaC, Containers, and Provenance

Load this file for manifests, lockfiles, CI workflows, infrastructure-as-code, and container
definitions. Confirm the artifact is actually used before reporting; record missing evidence as a
coverage limitation.

## Lockfiles and manifests

- Lockfile missing, untracked, or out of sync with the manifest. Risk: unreviewed installs and
  drift. Commit the lockfile and install from it (`npm ci`, `pnpm install --frozen-lockfile`,
  `yarn install --immutable`, `go mod download` then `go mod verify`).
- Multiple lockfiles for the same ecosystem. Risk: ambiguous resolution. Keep one and remove the
  others.
- `go.sum` missing entries or `GOFLAGS=-mod=mod` in CI. Risk: silent dependency changes. Require
  `-mod=readonly`.

## Provenance and integrity

- `npm audit signatures` unavailable or failing; unsigned packages. Risk: tampered tarballs. Note
  the gap; prefer signed packages and registry integrity.
- Go `go mod verify` failing; checksum database disabled via `GONOSUMDB`/`GONOSUMCHECK`/`GOFLAGS`.
  Risk: forged modules. Re-enable sumdb verification and pin versions.
- Unpinned base images, actions, or installers; downloads without a checksum. Risk: mutable
  artifacts. Pin digests, SHAs, and hashes.
- Model or binary files from external sources. Risk: unsafe deserialization or hidden payloads.
  Verify the publisher, hash, and provenance; prefer documented safe formats and scan before use.

## Typosquatting and dependency reputation

- Names that are one edit away from popular packages (for example `reqests`), unexpected scopes, or
  brand-new packages standing in for established ones. Risk: malicious code. Verify the registry
  entry and repository history.
- Abandoned, low-reputation, or unnecessary transitive dependencies. Risk: unpatched flaws. Remove
  or replace them.

## Install-time execution (lifecycle scripts)

- Lifecycle scripts in `package.json`: `preinstall`, `install`, `postinstall`, `prepare`,
  `prepublishOnly`, and `prepack`. Risk: code execution during install. Review each script; disable
  with `--ignore-scripts` where possible.
- `binding.gyp`/native addons fetched at build time; binaries downloaded by install scripts. Risk:
  untrusted native code. Prefer prebuilt, verified artifacts.
- Go `//go:generate` directives or `go run` in build scripts that fetch remote code. Risk:
  build-time RCE. Review and pin.

## Obfuscation, persistence, and exfiltration

Keep this scoped to supply-chain review; do not let it dominate the audit.

- **Obfuscated payloads:** base64/hex decode-then-exec, encrypted or XOR blobs with a local
  decryptor, minified code in otherwise unminified contexts, and long encoded one-liners. Risk:
  hidden code execution. Decode statically where safe and never execute it.
- **Persistence/backdoor patterns:** cron edits, systemd units, shell startup files, git hooks,
  npm lifecycle hooks, and CI steps that fetch and run remote code. Risk: persistence after the
  initial compromise. Trace who can write these files and whether the content is pinned.
- **Data exfiltration:** unknown domains/IPs, pastebins, raw gists, URL shorteners, and telemetry
  that sends source code, environment variables, or credentials. Risk: data loss. Identify the
  destination, payload, and trigger before reporting.

## Registries and dependency sources

- Custom registries in `.npmrc`, `.yarnrc`, `GOPROXY`, `GONOSUMDB`, or pip config. Risk:
  substitution attacks. Verify the owner and TLS.
- `git+` URLs, tarball URLs, `http://` sources, `file:` paths, and Go `replace` directives pointing
  at local paths, forks, or unpinned pseudo-versions. Risk: unreviewed code. Pin to a commit and
  review the fork.
- Dependency confusion: private package names that also exist publicly. Risk: public package
  wins resolution. Scope private packages and configure the registry explicitly.

## GitHub Actions and CI

- Third-party actions pinned by tag or branch instead of a full commit SHA. Risk: mutable action
  code. Pin by SHA and review updates.
- `pull_request_target` combined with checkout of the PR head or execution of PR code. Risk: secret
  exfiltration. Do not run untrusted code in that context.
- `${{ github.event.* }}` or other untrusted context interpolated directly into `run:`. Risk:
  script injection. Pass values through `env` and quote them.
- Excessive `permissions:` (write-all, `contents: write` on untrusted triggers). Risk: repo
  compromise. Default to `contents: read` and grant minimally.
- `actions/cache` keys or paths influenced by untrusted input; cache poisoning across branches.
  Risk: injected artifacts. Isolate caches and avoid restoring untrusted keys.
- Secrets exposed to fork PRs, artifact uploads containing credentials, or logs printing tokens.
  Risk: disclosure. Scope secrets to trusted events and mask outputs.

## Docker and containers

- `curl | bash`, `wget -O- | sh`, remote `ADD`, or installers without checksums. Risk: build-time
  RCE. Download, verify, then execute.
- Running as `root` with no `USER`; `--privileged`; broad capabilities. Risk: container escape
  impact. Use a non-root user and drop capabilities.
- Secrets in `ARG`/`ENV` or baked into layers. Risk: image leakage. Use build secrets or runtime
  injection.
- Base images without a pinned digest, or outdated tags. Risk: mutable and vulnerable bases. Pin
  digests and rebuild regularly.
- Writable root filesystem, host mounts, or exposed Docker socket. Risk: host compromise. Harden
  the runtime configuration.

## Kubernetes and infrastructure-as-code

- `privileged: true`, `hostPath`, `hostNetwork`, or `hostPID`. Risk: node compromise. Avoid or
  tightly restrict.
- RBAC wildcards (`*` verbs/resources) or `cluster-admin` bindings. Risk: full cluster control.
  Grant least privilege.
- Secrets in plain `ConfigMap`, `env`, or committed manifests. Risk: disclosure. Use a secret store
  and encryption at rest.
- Missing network policies, resource limits, or pod security admission. Risk: lateral movement and
  DoS. Add defaults and policies.
- Terraform/Helm values with public buckets, open security groups, or disabled encryption. Risk:
  data exposure. Review each resource against a baseline.
