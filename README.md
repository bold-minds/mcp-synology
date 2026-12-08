# mcp-synology

[![CI](https://github.com/bold-minds/mcp-synology/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/bold-minds/mcp-synology/actions/workflows/ci.yml)
[![CodeQL](https://github.com/bold-minds/mcp-synology/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/bold-minds/mcp-synology/actions/workflows/codeql.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/bold-minds/mcp-synology/badge)](https://securityscorecards.dev/viewer/?uri=github.com/bold-minds/mcp-synology)
[![Go Reference](https://pkg.go.dev/badge/github.com/bold-minds/mcp-synology.svg)](https://pkg.go.dev/github.com/bold-minds/mcp-synology)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Model Context Protocol server for Synology DSM 7.x. Read-only by default; write tools opt in via env var. One Go binary, stdio transport, no inbound network surface, OS-keyring password storage, 2FA with device-token persistence.

Built with the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk), matching the conventions established in [`bold-minds/mcp-ynab`](https://github.com/bold-minds/mcp-ynab).

## Status

Unit-tested against recorded DSM responses; not yet run against a live NAS.

Ships:

- DSM session auth (SID cookie) with device-token 2FA support and silent re-login on session expiry
- Host-locked outbound HTTP, TLS-verify on by default
- Read tools:
  - `synology_info` — model / firmware / uptime / CPU / RAM
  - `synology_utilization` — live CPU + memory
  - `synology_list_shares_admin` — admin view of configured shares (`SYNO.Core.Share`)
  - `synology_list_users` — DSM accounts (`SYNO.Core.User`)
  - `filestation_list_shares` / `filestation_list_folder` / `filestation_stat`
  - `downloads_list` — DownloadStation tasks
  - `backup_list_tasks` — HyperBackup last-run state
  - `docker_list_containers` — Container Manager containers
- Write tools (`SYNOLOGY_ALLOW_WRITES=1`):
  - `filestation_create_folder`, `filestation_delete` (needs `confirm=true`), `filestation_rename`
  - `downloads_create`, `downloads_pause`, `downloads_resume`, `downloads_delete` (needs `confirm=true`)

Not yet covered — Photos, VMM, Surveillance, Certificates, Task Scheduler, Snapshot, SecurityAdvisor. The subpackage layout under `internal/dsm/api/*` is shaped for these to land incrementally.

## Install

With Go 1.26 or newer:

```sh
go install github.com/bold-minds/mcp-synology/cmd/mcp-synology@latest
```

This puts `mcp-synology` in `$(go env GOPATH)/bin`.

Or download a prebuilt archive from [Releases](https://github.com/bold-minds/mcp-synology/releases): Linux, macOS and Windows, each for amd64 and arm64, with a `checksums.txt` and a CycloneDX SBOM per archive. Each release also publishes a container image to `ghcr.io/bold-minds/mcp-synology`.

## Connect

Use a dedicated DSM account for the server (see [2FA](#2fa)). Store its password in the OS keyring once, so it never sits in a config file:

```sh
read -rs DSM_PW && printf '%s' "$DSM_PW" | SYNOLOGY_USERNAME=claude mcp-synology store-password; unset DSM_PW
```

The server reads the password from `SYNOLOGY_PASSWORD`, then `SYNOLOGY_PASSWORD_FILE`, then the OS keyring (service `mcp-synology`, account = `SYNOLOGY_USERNAME`), and uses the first one it finds.

### Claude Code

```sh
claude mcp add synology \
  -e SYNOLOGY_BASE_URL=https://nas.lan:5001 \
  -e SYNOLOGY_USERNAME=claude \
  -- mcp-synology
```

Add `-e SYNOLOGY_INSECURE_SKIP_VERIFY=1` if the NAS uses a self-signed certificate, and `-e SYNOLOGY_ALLOW_WRITES=1` to register the write tools.

### Claude Desktop

Add to `claude_desktop_config.json`, with `command` set to the full path of the binary:

```json
{
  "mcpServers": {
    "synology": {
      "command": "/path/to/mcp-synology",
      "env": {
        "SYNOLOGY_BASE_URL": "https://nas.lan:5001",
        "SYNOLOGY_USERNAME": "claude"
      }
    }
  }
}
```

The password comes from the keyring entry stored above.

### Try it

Ask "Did last night's backup run?" Claude calls `backup_list_tasks`, which returns each HyperBackup task with its state, last result, and last and next run times.

## Layout

```
cmd/mcp-synology/                 main, subcommand dispatch
internal/config                   env + keyring loader
internal/secret                   redacting credential type
internal/dsm                      HTTP client, auth, device-token persistence, errors
internal/dsm/dsmtest              test helper: a *dsm.Client wired to an httptest server
internal/dsm/api/core             SYNO.Core.* bindings (system info, utilization, shares, users)
internal/dsm/api/filestation      SYNO.FileStation.* bindings
internal/dsm/api/downloadstation  SYNO.DownloadStation.Task bindings
internal/dsm/api/hyperbackup      SYNO.Backup.Task bindings (HyperBackup)
internal/dsm/api/docker           SYNO.Docker.Container bindings (Container Manager)
internal/tools                    MCP tool registrations
```

Adding a new DSM namespace = new subpackage under `internal/dsm/api/` + new file under `internal/tools/`. No flat-file growth.

## Configuration

```
SYNOLOGY_BASE_URL           https://nas.lan:5001           (required)
SYNOLOGY_USERNAME           service-account-name           (required)
SYNOLOGY_PASSWORD           <raw>                          (or PASSWORD_FILE, or keyring)
SYNOLOGY_PASSWORD_FILE      /run/secrets/dsm
SYNOLOGY_OTP                123456                         (first 2FA login only)
SYNOLOGY_STATE_DIR          ~/.local/state/mcp-synology    (device-token cache)
SYNOLOGY_INSECURE_SKIP_VERIFY=1                            (LAN self-signed certs)
SYNOLOGY_ALLOW_WRITES=1                                    (register write tools)
```

## 2FA

First run: set `SYNOLOGY_OTP=<code from your authenticator>`. DSM returns a `device_id` which is persisted to `SYNOLOGY_STATE_DIR`; subsequent runs re-authenticate silently without an OTP. The server logs in as soon as it starts, so one run from a terminal is enough:

```sh
SYNOLOGY_BASE_URL=https://nas.lan:5001 SYNOLOGY_USERNAME=claude SYNOLOGY_OTP=123456 mcp-synology
# wait for "starting on stdio", then Ctrl-C
```

Use a dedicated DSM service account (separate from the admin you use interactively). Grant only the shares it needs.

## Build & run

```sh
go build -o mcp-synology ./cmd/mcp-synology
./mcp-synology
```

Or via Docker:

```sh
docker build -t mcp-synology .
docker run --rm -i \
  -e SYNOLOGY_BASE_URL=https://nas.lan:5001 \
  -e SYNOLOGY_USERNAME=claude \
  -e SYNOLOGY_PASSWORD \
  -e SYNOLOGY_INSECURE_SKIP_VERIFY=1 \
  -v mcp-synology-state:/home/nonroot/.local/state/mcp-synology \
  mcp-synology
```

## Security posture

- Password wrapped in `secret.Secret` — every `fmt`/`json`/`slog` path returns `[REDACTED]`. Raw value reached only via `secret.Reveal()` (grep in review).
- `dsm.Sanitize()` scrubs `passwd=`, `otp_code=`, `_sid=`, `device_id=`, `SynoToken=` from any string before it leaves the process.
- Login params are POSTed in the form body — never on the query string.
- Host-lock `http.RoundTripper` refuses any request to a host other than the configured DSM.
- Write tools are *not registered* unless `SYNOLOGY_ALLOW_WRITES=1`, so they don't appear in `tools/list`.
- `filestation_delete` and `downloads_delete` additionally require `confirm=true` in the call arguments.

## License

MIT. See [LICENSE](LICENSE).
