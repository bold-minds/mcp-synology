# Changelog

All notable changes to `mcp-synology` are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial scaffold (v0.1 target) with the following tool surface:
  - **System (read):** `synology_info`, `synology_utilization`
  - **Admin (read):** `synology_list_shares_admin`, `synology_list_users`
  - **FileStation (read):** `filestation_list_shares`, `filestation_list_folder`, `filestation_stat`
  - **DownloadStation (read):** `downloads_list`
  - **HyperBackup (read):** `backup_list_tasks`
  - **Docker / Container Manager (read):** `docker_list_containers`
  - **Write tools (gated by `SYNOLOGY_ALLOW_WRITES=1`):**
    - FileStation: `filestation_create_folder`, `filestation_delete` (requires `confirm=true`), `filestation_rename`
    - DownloadStation: `downloads_create`, `downloads_pause`, `downloads_resume`, `downloads_delete` (requires `confirm=true`)
- DSM session authentication with:
  - Password resolution from env / file / OS keyring
  - 2FA via OTP on first login, device-token persistence for subsequent starts (0600 state file)
  - Silent re-login on DSM session-expired codes (105/106/107/119) returned from any API namespace
- `secret.Secret` redacting credential type — every `fmt`/`json`/`slog`/`text` path returns `[REDACTED]`.
- `dsm.Sanitize()` scrubs both form-encoded (`key=value`) and JSON-encoded (`"key":"value"`) credential params.
- Host-locked `http.RoundTripper` refuses outbound requests to any host other than the configured DSM.
- TLS verification enabled by default; `SYNOLOGY_INSECURE_SKIP_VERIFY=1` opt-in for self-signed LAN certs.
- Stdio transport only; no inbound network surface.
- Subpackage-per-namespace layout under `internal/dsm/api/*` to scale with DSM's large API surface.

## Security

- Write tools are **not registered** at startup when `SYNOLOGY_ALLOW_WRITES=1` is absent — they do not appear in `tools/list` and cannot be invoked.
- Destructive write tools (`filestation_delete`, `downloads_delete`) require an explicit `confirm=true` argument as defense in depth.
- Credentials are **POSTed** in the form body for every DSM call — never present on the query string or in access logs.

[Unreleased]: https://github.com/bold-minds/mcp-synology/compare/HEAD
