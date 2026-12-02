# Node / TypeScript Manual Review Checklist

Load this file when the target contains Node.js or TypeScript source. Each entry names the sink or
pattern to grep, the risk, and the remediation. Confirm attacker control and reachability before
reporting; otherwise record a hardening note.

## Command execution

- `child_process.exec` / `execSync` with interpolated input; `spawn` or `execFile` with
  `shell:true` and untrusted arguments. Risk: arbitrary command execution. Prefer `execFile`/
  `spawn` without a shell and pass argument arrays.
- Shelling out to `git`, `tar`, `ffmpeg`, or `find` with user-controlled flags. Risk: option
  injection. Use `--` and allowlists.

## Dynamic code execution

- `eval`, `new Function`, `vm.runInNewContext`/`runInThisContext`, `setTimeout`/`setInterval` with
  string arguments. Risk: RCE. Remove dynamic evaluation; parse data instead.
- Dynamic `require()` or `import()` of user input. Risk: arbitrary module loading. Allowlist module
  names.

## Prototype pollution

- Writes to `__proto__`, `constructor.prototype`, or `prototype` from parsed JSON; recursive
  deep-merge/clone helpers without key filtering. Risk: privilege or logic bypass. Reject dangerous
  keys and use `Object.create(null)` or vetted merge utilities.
- `lodash.merge`, `merge`, or `deepmerge` on untrusted objects without an allowlist. Risk: polluted
  prototypes. Upgrade and sanitize keys.

## Path traversal and file access

- `fs.readFile`/`writeFile`/`createReadStream` and `path.join` with request-derived paths; missing
  `path.resolve` containment check. Risk: arbitrary file read/write. Resolve and verify the path
  stays under an allowed root.

## SSRF and outbound requests

- `fetch`, `http.request`, or `axios` to user-controlled URLs. Risk: access to internal services or
  cloud metadata. Enforce an allowlist and block loopback, link-local, and private ranges after DNS
  resolution.
- Redirect following to internal hosts; URL parsers that accept `file:`, `gopher:`, or credentials
  in the authority. Risk: protocol smuggling. Restrict schemes and revalidate redirects.

## Unsafe deserialization and parsing

- `node-serialize`, `serialize-javascript` evaluated output, `yaml.load` without a safe schema,
  `JSON.parse` feeding privileged flows without schema validation. Risk: code execution or type
  confusion. Use safe parsers and validate with a schema.
- `multipart` or archive parsers extracting to disk without limits. Risk: zip slip and disk
  exhaustion. Bound size and sanitize entry names.

## Tokens and cryptography

- `Math.random()` for IDs, tokens, reset codes, or nonces. Risk: predictable values. Use
  `crypto.randomBytes` or `crypto.randomUUID`.
- JWT verification with `algorithms` omitted, `alg: "none"` accepted, or no `iss`/`aud` checks.
  Risk: signature bypass. Pin algorithms and validate claims.
- Hardcoded keys or `crypto.createCipher` (deprecated, no IV). Risk: weak encryption. Use
  `createCipheriv` with random IVs and a key store.

## Framework and middleware

- Express/Fastify/Nest route registration before authentication middleware, or public bypass paths
  that skip auth. Risk: unauthenticated access. Mount auth before protected routes and test the
  bypass list.
- CORS `Access-Control-Allow-Origin: *` together with credentials; reflected origins. Risk:
  cross-origin data theft. Use an explicit origin allowlist.
- Missing CSRF protection on cookie-authenticated state changes. Risk: CSRF. Use SameSite cookies
  plus tokens.
- `express.json` / `urlencoded` without a `limit`. Risk: memory/CPU DoS. Set a small body limit.
- Missing Helmet or equivalent security headers; permissive CSP. Risk: XSS impact. Set headers
  deliberately.

## ReDoS and input handling

- Nested quantifiers or backtracking regexes applied to user input. Risk: CPU exhaustion. Use
  linear-time patterns or a safe-regex check; cap input length.

## XSS sinks

- `innerHTML`, `outerHTML`, `document.write`, `dangerouslySetInnerHTML`, and template engines that
  do not escape by default. Risk: stored/reflected XSS. Escape output or use a sanitizer; prefer
  text nodes.
- Rendering user URLs into `href`/`src` without scheme validation. Risk: `javascript:` execution.
  Allow only `http`/`https`.

## TLS and secrets

- `NODE_TLS_REJECT_UNAUTHORIZED=0`, `rejectUnauthorized: false`, or
  `tls.connect({ rejectUnauthorized: false })`. Risk: man-in-the-middle. Remove and fix the trust
  store.
- Secrets exposed to client bundles via `VITE_`, `NEXT_PUBLIC_`, or webpack `DefinePlugin`. Risk:
  public disclosure. Keep secrets server-side.
- Secrets in logs, error responses, or telemetry. Risk: leakage. Redact structured fields.

## Dependencies

- `dependencies` names that do not match their registry scope, `file:`/`git+`/tarball entries, or
  install scripts. Risk: dependency confusion and code execution at install time. Cross-check
  `references/supply-chain.md`.
