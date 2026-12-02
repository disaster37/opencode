# opencode

A single source of truth for my OpenCode global setup. Clone this repository into `~/.config/opencode` and OpenCode
picks up the agents, commands, skills, MCP servers, and providers defined here.

## What's included

| Category | Contents |
| --- | --- |
| Agents | `orchestrator`, `architect`, `coder`, `code-reviewer`, `security` (executes `/security-audit`; zero-trust, evidence-based) |
| Commands | `/full-cycle`, `/go-init`, `/security-audit` |
| Skills | go-init — scaffold a Go repo (cli, library, service, operator) with a clean-architecture layout and Dagger pipeline; security-audit — deep evidence-based audit (Go + Node first-class) |
| MCP servers | `context7` (remote), `playwright` (local), `headroom` (local) |
| Providers | `byteplus`, `headroom` (plus the built-in `llmgateway`) |

## Fresh install

### 1. Install OpenCode V2

```bash
curl -fsSL https://opencode.ai/v2/install | bash
```

### 2. Clone into `~/.config/opencode`

If the directory does not exist yet:

```bash
git clone https://github.com/disaster37/opencode.git ~/.config/opencode
```

If `~/.config/opencode` already exists and is not empty, clone into it in place:

```bash
cd ~/.config/opencode
git init
git remote add origin https://github.com/disaster37/opencode.git
git fetch
git checkout -f -t origin/main
```

> **Warning:** `git checkout -f` overwrites tracked files in the current directory. Back up any local edits first.

### 3. Configure secrets

The byteplus API key is read from a file, never committed:

```bash
mkdir -p ~/.config/opencode/secrets
printf '%s' '<your-byteplus-key>' > ~/.config/opencode/secrets/byteplus.key
```

### 4. Authenticate providers

- **llmgateway** is a built-in provider. Log in once:

  ```bash
  opencode auth login llmgateway
  ```

- **context7** is a remote MCP server; complete its OAuth flow with the `/mcps` command in the TUI.
- **headroom** and **playwright** are optional local MCP servers. `headroom` expects a binary at
  `/home/user/.local/bin/headroom`; adjust or remove the entry in `opencode.jsonc` if your path differs. `playwright`
  runs via `npx`.

## Usage

### Agents

| Agent | Mode | Model | Role |
| --- | --- | --- | --- |
| `orchestrator` | primary | `llmgateway/deepseek-v4.1-flash` | Chains subagents; never edits or runs shell itself. |
| `architect` | all | `llmgateway/deepseek-v4-pro` | Stress-tests designs and writes implementation-ready plans. |
| `coder` | all | `llmgateway/deepseek-v4.1-flash` | Implements changes, then simplifies them. |
| `code-reviewer` | all | `llmgateway/deepseek-v4-pro` | Code review and OWASP/CWE security audit. |
| `security` | all | `llmgateway/deepseek-v4.1-flash-cyber` | Executes `/security-audit` (zero-trust, evidence-based). |

### Commands

- `/full-cycle` — plan → code+simplify → review+audit, driven by the `orchestrator`.
- `/go-init <module-path>` — scaffold a new Go repository using the `go-init` skill.
- `/security-audit [path] [--diff [base]] [--triage] [--full] [--fix]` — deep severity-ranked security audit.
  It uses the `security` agent model `llmgateway/deepseek-v4.1-flash-cyber`, which may require an
  enterprise plan. If that model is unavailable, override it for a run
  (`opencode run --model llmgateway/deepseek-v4.1-flash "/security-audit ."`) or change
  `agents.security.model` in `opencode.jsonc`. The command is not universally runnable without
  this caveat.

### Skills

The `security-audit` skill holds the audit procedure and references (`go`, `node`, `supply-chain`,
`appsec`), loaded by the `security` agent. It writes a severity-ranked report to
`.opencode/audits/`; target repositories may want to gitignore that directory.

The `go-init` skill scaffolds a Go project with a Dagger pipeline, CI, and release automation, in one of four
archetypes. **cli** generates a thin `cmd/` entrypoint wiring `internal/{domain,repository,service,handler,config}`.
**library** exposes a stable root package (`import "<module>"`) with the implementation kept under `internal/`.
**service** ships an HTTP API (`net/http`) with the same clean-architecture slice and an optional **Nuxt 4 + Nuxt UI
v4** SPA embedded into the binary (`web/` → `internal/web/static` → `//go:embed all:static`). **operator** scaffolds a
Kubernetes operator on the operator-sdk v4 layout with an `operator-sdk-extra/v3` multiphase reconciler, where Dagger
replaces the Makefile. Optional directories (`pkg/`, `api/`, `config/`, `migrations/`, `scripts/`, `tests/`) are
documented and added only when needed. See the skill's `references/` (`project-layout.md`, `dagger-pipeline.md`,
`webapp.md`, `operator.md`, `ci-and-release.md`, `best-practices.md`) for the details. Invoke it via `/go-init` or by
asking OpenCode to load the `go-init` skill.

## Updating

From inside `~/.config/opencode`:

```bash
git pull
```

## Security

- **Never commit secrets.** The byteplus key lives in `secrets/byteplus.key`, which is gitignored.
- The repository only ever references the key as `{file:./secrets/byteplus.key}`.
- **Rotate the previously plaintext byteplus key** — it was stored in cleartext before this migration and should be
  considered compromised.
- `service.json` is machine-local and gitignored.

## Customization

Per-project overrides go in a project-local `.opencode/` directory; global defaults live here. Adjust MCP servers,
providers, or agent permissions in `opencode.jsonc` as needed.

## License

MIT — see [LICENSE](LICENSE).
