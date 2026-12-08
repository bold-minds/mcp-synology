# Contributing to mcp-synology

Thanks for your interest in contributing. This project is deliberately small and security-sensitive — please read this file before opening a PR.

## Ground rules

1. **Write tools are gated behind `SYNOLOGY_ALLOW_WRITES=1`** and destructive ones additionally require `confirm=true` in arguments. PRs that relax these gates or introduce new destructive writes without `confirm=true` will be closed.
2. **No new dependencies without a compelling reason.** Every dep is an attack surface. The current direct set is intentionally minimal (MCP SDK + `go-keyring`, and their transitives). A PR adding a direct dependency should explain in the description why a stdlib solution will not work.
3. **Security-sensitive files require extra scrutiny.** `internal/secret/*`, `internal/dsm/client.go`, `internal/dsm/auth.go`, `internal/dsm/transport.go`, and `internal/dsm/errors.go` touch the credential or HTTP path. Changes should include a test that demonstrates the new behavior does not leak credentials.
4. **Never log or format a credential directly.** `secret.Reveal()` is called in exactly one place (setting the DSM login password on the outbound POST body). New callers are a security change that must be justified in the PR description.
5. **Never put credentials on the URL.** DSM access logs include full URLs. Every DSM call must be a `POST` with params in the form body. This is enforced by test `TestDoPostsParamsInBodyNotQuery`.
6. **Code of Conduct applies.** See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Reporting security issues

**Do not open a public issue for security problems.** See [SECURITY.md](SECURITY.md) for the private reporting channel.

## Development setup

Requirements:

- Go 1.26 or newer (see `go.mod`)
- `git`
- (optional) `docker` — only needed to build/test the container image
- (optional) A DS1618+ or any DSM 7.x NAS for live testing. None of the tests require a live DSM; the suite uses `httptest.Server` stubs.

Clone and install dev tools:

```bash
git clone https://github.com/bold-minds/mcp-synology
cd mcp-synology
go mod download
# Pins match CI (.github/workflows/ci.yml).
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
go install github.com/securego/gosec/v2/cmd/gosec@v2.30.0
```

## Running checks locally

All of the following must pass before a PR merges — CI enforces them.

```bash
test -z "$(gofmt -l .)"           # formatting
go vet ./...                      # static checks
staticcheck ./...                 # extra lints
go test -race -shuffle=on ./...   # race-detected tests, random order
govulncheck ./...                 # known-vuln scan against current Go + deps
gosec -quiet ./...                # security-focused static analysis
```

## Running the server locally

```bash
echo -n 'your-dsm-password' | SYNOLOGY_USERNAME=claude go run ./cmd/mcp-synology store-password  # one-time
export SYNOLOGY_BASE_URL=https://your-nas:5001
export SYNOLOGY_USERNAME=claude
go run ./cmd/mcp-synology
```

The server reads JSON-RPC messages from stdin and writes responses to stdout. **Never print to stdout from your own code** — it corrupts the transport framing. Use `log.Printf` (already redirected to stderr in `main.go`) or `os.Stderr` directly.

## Adding a DSM namespace

Adding a new DSM namespace should not require touching unrelated code.

1. Create `internal/dsm/api/<namespace>/<namespace>.go`. Keep it a thin wrapper around `dsm.Client.Do()` that assembles params and decodes the typed response.
2. Create `internal/dsm/api/<namespace>/<namespace>_test.go` that uses `dsmtest.NewClient` to verify:
   - Correct `api=`, `method=`, `version=` on the outbound body.
   - Correct param names and encoding for every call.
   - Typed decoding of a realistic response.
3. Create `internal/tools/<namespace>.go` with `register*Reads` / `register*Writes` functions.
4. Wire them into `internal/tools/register.go`.
5. Update the tool table in [README.md](README.md).
6. Add a `### Added` entry in [CHANGELOG.md](CHANGELOG.md) under `[Unreleased]`.

## Commit messages

Format: `<scope>: <subject>` where scope is one of `dsm`, `tools`, `config`, `secret`, `ci`, `docs`, `deps`, `docker`, or a specific DSM namespace (`filestation`, `downloadstation`, `core`, `docker`, `hyperbackup`, ...).

Examples:

```
dsm: fix session-expired re-auth for non-Auth namespaces
filestation: add list with offset/limit paging
secret: extend Sanitize() to JSON-encoded _sid payloads
docs: document DS1618+ compatibility notes
```

Keep subject lines under 72 characters. Use the body for the why.

## Pull request checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` passes
- [ ] `staticcheck ./...` passes
- [ ] `go test -race ./...` passes
- [ ] `govulncheck ./...` passes
- [ ] `CHANGELOG.md` updated under `[Unreleased]`
- [ ] If touching any file in the security-sensitive list above: a test demonstrates the new code path does not leak credentials
- [ ] If adding a dependency: justification in the PR description
- [ ] If adding a tool: README tool table and `CHANGELOG.md` updated

## License

By contributing you agree that your contributions will be licensed under the [MIT License](LICENSE).
