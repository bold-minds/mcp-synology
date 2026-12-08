# Assumptions

Non-obvious assumptions baked into `mcp-synology`. When one of these becomes false, the corresponding behavior must be revisited.

## DSM API

### API versions are hard-coded per endpoint

Each `internal/dsm/api/*` package calls `dsm.Client.Do()` with an explicit `version` integer that matches what DSM 7.2 documents or what the community Python libraries call. DSM has historically added new versions without removing old ones, so this is safe across minor DSM upgrades, but a future major DSM release *could* deprecate a version.

**Why:** simpler than runtime version negotiation; failure mode is a clean DSM error rather than silently falling back.

**Revisit when:** DSM 8.x ships, or any tool starts returning DSM error code 400 with `method not supported`.

### Session-expired codes are namespace-agnostic

DSM returns codes 105/106/107/119 from any API namespace when the SID cookie is stale — not just from `SYNO.API.Auth`. `dsm.Do()` triggers a silent re-login on any of these codes regardless of which namespace raised them.

**Why:** observed behavior in the wild; confirmed by the cmeans reference implementation.

**Revisit when:** DSM adds per-namespace session states (unlikely but possible).

### Credentials must be POSTed, never on the URL

DSM's access log records full URLs. Putting `passwd=` on the query string leaks credentials to any operator with log access. All our DSM calls POST params in the form body. This is enforced by `TestDoPostsParamsInBodyNotQuery` and is the single most important DSM-hygiene invariant.

**Revisit when:** never.

## Authentication

### One DSM instance per process

v0.1 is single-NAS. Multi-NAS support will land in v0.2+ as a map keyed by alias. The current `config.Config` struct and `dsm.Client` are explicitly shaped for 1:1 to make the v0.2 transition straightforward but we do not claim support today.

### 2FA device token is the happy path

We deliberately implement device-token persistence (cmeans' design) so 2FA-enabled accounts do not require an OTP on every server start. On first run, `SYNOLOGY_OTP=<code>` is consumed and DSM returns a device token that is persisted to the state dir at 0600. Subsequent runs reuse the token and do not prompt for OTP.

**Why:** running a dedicated non-2FA service account (atom2ueki's design) is simpler but weaker. Device tokens are scoped to the (user, device-name, DSM host) triple and can be revoked from DSM's UI.

**Revisit when:** DSM changes device-token semantics, or we add a `logout --forget-device` subcommand.

### Password is held in memory for the lifetime of the process

After `Login()`, the raw password is retained in the `Client` struct so silent re-authentication on session expiry can succeed without user intervention. The value is wrapped in `secret.Secret` at every other layer of the system; only `cmd/mcp-synology/main.go` hands the raw string into the client.

**Why:** re-login on 106/119 needs to happen transparently and cannot block on a prompt.

**Revisit when:** we add refresh-token-style re-auth that does not require the raw password.

## Tool behavior

### Paths are DSM-absolute and start with `/`

All FileStation tools require `path` / `folder_path` to start with `/`. We reject anything else at the tool boundary before burning a DSM call. Paths containing a NUL byte are also rejected. We do NOT reject `..` today; DSM enforces share boundaries server-side, but we should consider rejecting `..` prophylactically if a path-traversal report surfaces.

### `filestation_delete` and `downloads_delete` require `confirm=true`

An LLM that can call delete with a plausible path is one prompt-injection away from losing data. The `confirm=true` argument is a structural safeguard in addition to the `SYNOLOGY_ALLOW_WRITES=1` env gate. Both must be true for a delete to execute.

### URI schemes for downloads are allow-listed

`downloads_create` accepts only `http://`, `https://`, `ftp://`, `ftps://`, and `magnet:` URIs. `file://`, `javascript:`, `gopher://`, and anything else is rejected at the tool boundary. This is defense in depth — DSM's DownloadStation would likely refuse most of these anyway, but rejecting locally keeps the blast radius off the NAS.

## Transport and TLS

### Default posture is verify-on

TLS certificate verification is on by default. `SYNOLOGY_INSECURE_SKIP_VERIFY=1` is an explicit opt-in for the very common case of a self-signed DSM cert on a LAN hostname. We never enable it silently, and we do not warn-and-continue on cert failures.

**Why:** most home DSMs have self-signed certs; requiring an explicit opt-in keeps users aware of the tradeoff.

### Host-lock is based on URL hostname only

The `hostLock` RoundTripper compares `req.URL.Hostname()` case-insensitively against the configured DSM host. It does NOT pin by IP or by certificate fingerprint. An attacker with control of the client's DNS resolver could point the hostname at a different IP and (with `SYNOLOGY_INSECURE_SKIP_VERIFY=1`) intercept the SID.

**Why:** DNS-based MITM on a LAN is out of scope for v0.1; hostname-only host-lock is defense-in-depth, not a primary control.

**Revisit when:** we add pinned-cert support as a user-visible option, or we move to SPKI pinning.

## Platform

### Target is DS1618+ on DSM 7.2, x86_64

v0.1 was designed and unit-tested against documentation and community libraries for DS1618+; it has not yet been run against a live NAS. The MCP server runs on the user's *client* machine, not on the NAS, so Synology hardware compatibility is not a constraint for the binary itself — only for the DSM APIs it calls. Namespaces like `SYNO.Virtualization.VMM` or `SYNO.SurveillanceStation.*` require the corresponding DSM package to be installed.

**Revisit when:** v0.2 adds VMM or Surveillance Station tools.
