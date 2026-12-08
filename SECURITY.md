# Security Policy

`mcp-synology` mediates access to a Synology NAS, which typically holds personal data and — with an admin account — can delete files, shares, users, and downloads. Security issues are taken seriously.

## Supported versions

Only the **latest released minor version** receives security patches.

| Version | Supported |
| ------- | --------- |
| `0.1.x` | Yes       |

When a newer minor version ships, `0.1.x` stops receiving patches.

## Reporting a vulnerability

**Do not open a public GitHub issue for security problems.**

Report privately via **[GitHub Security Advisories](https://github.com/bold-minds/mcp-synology/security/advisories/new)**. This creates a confidential channel between you and the maintainers.

### What to include

- A description of the issue and its impact
- Steps to reproduce or a proof-of-concept
- The version of `mcp-synology` affected (`mcp-synology version` output)
- DSM version and model, if relevant
- Your Go version and OS, if relevant
- Any suggested mitigation

## In scope

Issues affecting confidentiality, integrity, or availability of the user's DSM data or session via this server:

- **Credential leakage** through any code path — logs, errors surfaced to MCP clients, serialized structs, stack traces, `fmt` verbs, JSON output, env inheritance to subprocesses, keyring misuse, device-token file permissions, process argv exposure.
- **Host-lock bypass** — any way to cause outbound DSM requests (with SID cookie) to reach a host other than the configured DSM (including via redirects, URL parser edge cases, case/port variants, homograph attacks).
- **SSRF** via a tool argument, DSM response field, or a crafted config value.
- **Write-gate bypass** — any way to invoke a mutation tool (`filestation_create_folder`, `filestation_delete`, `filestation_rename`, `downloads_create`, `downloads_pause`, `downloads_resume`, `downloads_delete`) without `SYNOLOGY_ALLOW_WRITES=1`.
- **Confirmation bypass on destructive ops** — any way to execute `filestation_delete` or `downloads_delete` without `confirm=true`.
- **Path-traversal or injection** through tool arguments into DSM API parameters (`folder_path`, `path`, `name`, `destination`, `uri`) that cause DSM to act outside the user's intended scope.
- **Session handling** — any bug in the re-authentication loop that causes an expired SID to be retried indefinitely, a stale SID to be silently used, or a 2FA prompt to be bypassed when the stored device token is invalid.
- **Device-token file** — readable by other local users (must be 0600), persisted to an unexpected location, or shared across DSM hosts/users.
- **TLS defaults** — any way to cause the client to accept an invalid cert when `SYNOLOGY_INSECURE_SKIP_VERIFY=1` is NOT set.
- **Dependency vulnerabilities** that are actually reachable from our code.
- **Supply chain** — typosquatted deps, unpinned transitive deps, compromised release artifacts.

## Out of scope

- Social engineering of a user into configuring a malicious DSM URL or a service account with too much privilege.
- Compromise of the user's local machine, MCP client, or DSM appliance.
- Attacks on DSM itself (report those to Synology).
- Issues that require physical access to the running process (e.g. reading `/proc/PID/environ` with elevated privileges).
- Denial-of-service via a local prompt-injected LLM session against the user's own DSM.
- Findings from automated scanners without a working proof-of-concept.

## Response SLA

Best effort, because this is a small project:

- **Initial acknowledgement**: within 3 business days.
- **Triage + severity assessment**: within 7 business days.
- **Fix + release**: depends on severity. Critical/High issues are prioritized over feature work.

You will be credited in the release notes unless you request otherwise.

## Security design notes

Files on the credential / HTTP path. Any PR touching them should be reviewed for security implications:

- `internal/secret/secret.go` — redacting credential type; only `Reveal()` caller is `cmd/mcp-synology/main.go`.
- `internal/dsm/client.go` — envelope parsing, `Do()` with re-auth, outbound request assembly.
- `internal/dsm/auth.go` — `Login`/`Logout`, device-token persistence.
- `internal/dsm/transport.go` — host-locked RoundTripper, TLS config.
- `internal/dsm/errors.go` — `Sanitize()` scrubs credential-bearing params in form and JSON form.
- `cmd/mcp-synology/main.go` — env parsing, startup sequencing, error path sanitization.
- `internal/config/config.go` — password resolution, state dir selection.
