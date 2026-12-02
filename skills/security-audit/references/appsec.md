# Application Security Domains (OWASP Top 10:2025 + AI/LLM)

Load this file for cross-cutting application logic. Map each finding to a primary OWASP category
and a secondary CWE when useful. Cross-reference `go.md` and `node.md` for language-specific sinks.

## A01 — Broken Access Control

- Missing object-level authorization (IDOR): handlers fetch by ID without checking ownership or
  tenant. Risk: horizontal privilege escalation.
- Missing function-level authorization: admin routes rely on UI hiding or client checks. Risk:
  vertical escalation.
- Path or parameter tampering that changes the acting user/tenant; mass assignment of role fields.
  Risk: privilege escalation.
- Remediation: enforce authorization server-side at every object and action boundary; deny by
  default; test with two tenants.

## A02 — Security Misconfiguration

- Debug endpoints, verbose errors, directory listing, default accounts, or permissive CORS enabled
  in production. Risk: information disclosure and bypass.
- Insecure framework defaults (sessions, cookies, headers, TLS). Risk: hijacking and MITM.
- Remediation: explicit production configuration, secure defaults, and configuration tests.

## A03 — Software Supply Chain Failures

- Vulnerable, typosquatted, or unsigned dependencies; unpinned CI actions; mutable images. Risk:
  compromise before runtime.
- See `references/supply-chain.md` for the full checklist and scanner matrix.

## A04 — Cryptographic Failures

- Weak ciphers/modes, ECB, static IVs, short keys, or missing encryption for sensitive data at rest
  or in transit. Risk: confidentiality loss.
- Hardcoded keys or secrets in source, images, or logs. Risk: full compromise.
- Remediation: vetted libraries, AEAD modes, key management/rotation, and TLS everywhere.

## A05 — Injection

- SQL/NoSQL, command, LDAP, XPath, template, header, and log injection. Risk: data access, RCE, or
  log forging.
- Trace each source (request, file, queue, environment) to its sink; use parameterization and
  context-aware encoding. See `go.md` and `node.md`.

## A06 — Insecure Design

- Missing rate limits, abuse controls, or resource quotas on expensive or sensitive actions. Risk:
  brute force, enumeration, and denial of service.
- Trust boundaries that assume a trusted client, hidden endpoints, or unguessable URLs. Risk:
  bypass.
- Business-logic flaws (negative quantities, replay, race conditions on balances). Risk: financial
  or data loss.
- Remediation: threat-model the flow, add server-side limits, and make state transitions atomic.

## A07 — Authentication Failures

- Weak password policy, missing lockout, credential stuffing exposure, insecure reset flows. Risk:
  account takeover.
- Session/JWT issues: no expiry, no rotation, no revocation, missing `iss`/`aud`, `alg` confusion.
  Risk: replay and forgery.
- Missing MFA on privileged actions; recovery codes stored insecurely. Risk: escalation.
- Remediation: vetted auth libraries, short-lived tokens, rotation/revocation, and MFA for admins.

## A08 — Software and Data Integrity Failures

- Unsigned updates or plugins; deserialization of untrusted data; auto-update without verification.
  Risk: RCE.
- Client-side trust of server-provided integrity fields; CI artifacts consumed without checksums.
  Risk: tampering.
- Remediation: signatures/checksums, safe parsers, and verified artifact promotion.

## A09 — Logging and Alerting Failures

- Secrets, tokens, passwords, or PII written to logs, traces, or error trackers. Risk: disclosure.
- No audit trail for authentication, authorization, or admin actions; no alerting on failures.
  Risk: undetected compromise.
- Remediation: structured redaction, audit events, retention, and alerts on security-relevant
  failures.

## A10 — Mishandling of Exceptional Conditions

- Fail-open authorization on errors; catch blocks that continue privileged flows. Risk: bypass.
- Stack traces, SQL errors, or internal paths returned to clients. Risk: information disclosure.
- Panics or unhandled rejections reachable from input; unbounded retries. Risk: DoS.
- Remediation: fail closed, return generic errors, log details server-side, and bound retries.

## AI/LLM (one domain, not the dominant lens)

- Prompt injection from untrusted content (documents, web pages, tool output) that can redirect
  the model. Risk: instruction hijack and data exfiltration.
- Tool-call authorization: model-chosen tools execute with the user's full privileges and no
  per-call confirmation. Risk: destructive or exfiltrating actions.
- Unbounded agent loops, missing cost/token caps, or unrestricted retrieval scope. Risk: runaway
  spend and data overreach.
- Secrets or system prompts placed in context and recoverable through output. Risk: disclosure.
- Remediation: treat model output as untrusted, authorize each tool call, sandbox retrieval, cap
  iterations/cost, and isolate secrets from context.

## Trust-boundary mapping

For every audit, list:

- **Entry points:** HTTP routes, CLI args, queue consumers, webhooks, cron jobs, file uploads.
- **Sinks:** shell, SQL, templates, filesystem, outbound HTTP, deserializers, logs.
- **Reach:** which entry points can reach which sinks, including via shared libraries.
- **Sensitive data:** credentials, tokens, PII, tenant data, and where they are stored or logged.
- **Boundaries:** where identity or trust changes (gateway → service, service → database,
  worker → external API).
