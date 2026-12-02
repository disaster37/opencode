# Go Manual Review Checklist

Load this file when the target contains Go source. Each entry names the sink or pattern to grep,
the risk, and the remediation. Cite `file:line` and follow call sites before calling something a
finding; a sink with no attacker-controlled reachability is a hardening note.

## Command and shell injection

- `exec.Command` / `exec.CommandContext` with untrusted arguments; `sh -c` or `bash -c` wrappers
  that interpolate input. Risk: arbitrary command execution. Prefer `os/exec` without a shell and
  pass arguments as separate slice elements.
- `syscall.Exec`, `os.StartProcess`, and shelling out to `git`/`tar`/`find` with user-controlled
  flags. Risk: option injection and RCE. Use explicit `--` separators and allowlists.

## SQL injection

- String-concatenated queries passed to `database/sql` `Query`/`Exec`; `fmt.Sprintf` building SQL
  from request data. Risk: data theft or modification. Use placeholders and argument binding.
- Dynamic identifiers (table/column names) from input. Risk: injection where placeholders are not
  possible. Allowlist identifiers.

## Template injection

- `text/template` rendering untrusted data that is later treated as markup or code; `html/template`
  applied to non-HTML sinks. Risk: XSS or template execution. Use `html/template` for HTML and keep
  user data out of template source.

## Path traversal and file access

- `filepath.Join`, `os.Open`, `os.Create`, `os.ReadFile`, `os.Remove` with request-derived paths and
  no containment check. Risk: arbitrary read/write. Clean the path and verify it stays under an
  allowed root; use `os.Root` (Go ≥1.24) for sandboxed access.

## Randomness and cryptography

- `math/rand` / `math/rand/v2` used for tokens, session IDs, nonces, or keys. Risk: predictable
  values. Use `crypto/rand`.
- MD5, SHA-1, or unsalted fast hashes for passwords or integrity. Risk: forgery and cracking. Use
  `bcrypt`, `argon2`, or a vetted password-hashing package.
- Hardcoded encryption keys, IVs, or JWT secrets in source or config. Risk: full compromise after
  disclosure. Load from a secret store and rotate.

## TLS

- `tls.Config{InsecureSkipVerify: true}`. Risk: man-in-the-middle. Remove it; pin a CA bundle when
  needed.
- `MinVersion` below TLS 1.2, or `MinVersion` unset on custom configs. Risk: downgrade. Set
  `MinVersion: tls.VersionTLS12` or higher.

## Unsafe code and deserialization

- `unsafe.Pointer` arithmetic, cgo pointer passing, or `//go:linkname` on untrusted data. Risk:
  memory corruption. Isolate and review; avoid for input parsing.
- `encoding/gob` decoding untrusted bytes; `json.Unmarshal` into interface/mutable types that later
  drive privileged actions. Risk: type confusion or unexpected behavior. Decode into concrete types
  with validation.

## Archive extraction

- `archive/tar` / `archive/zip` extraction using entry names without sanitization. Risk: archive
  slip, overwriting files outside the destination. Reject absolute paths and `..`, and verify the
  resolved path stays under the destination.

## HTTP server hardening

- `http.Server` without `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, or `IdleTimeout`.
  Risk: Slowloris and resource exhaustion. Set finite timeouts.
- `WriteTimeout: 0` with streaming or long handlers. Risk: unbounded connections. Bound durations
  and body sizes (`http.MaxBytesReader`).

## Authentication and sessions

- JWT parsing without a pinned method: `jwt.Parse` accepting `alg` from the token, or accepting
  `HS256`/`none` when the key is asymmetric. Risk: signature bypass. Use `jwt.ParseWithClaims` with
  an explicit method allowlist and validate `iss`, `aud`, and expiry.
- Session cookies missing `HttpOnly`, `Secure`, or `SameSite`; predictable session IDs. Risk:
  hijacking. Set the attributes and use `crypto/rand`.
- Password reset or verification tokens that are guessable or never expire. Risk: account takeover.

## Errors, concurrency, and resource safety

- Returning raw `err` values, SQL errors, or stack traces to clients. Risk: information disclosure.
  Log details server-side; return generic messages.
- Unbounded goroutines, missing `context` cancellation, DB rows/connections not closed, or lock
  misuse around security decisions. Risk: DoS and race conditions. Bound concurrency, defer
  `Close`, and review lock ordering.
- `panic` reachable from request input without recovery middleware. Risk: process crash and stack
  disclosure. Validate input and add recovery at the boundary.

## Go modules

- `replace` directives pointing at local paths, forks, or unpinned pseudo-versions; suspicious
  `GOPROXY`/`GONOSUMDB`/`GOFLAGS` settings. Risk: dependency substitution. Cross-check
  `references/supply-chain.md` and run `go mod verify`.
