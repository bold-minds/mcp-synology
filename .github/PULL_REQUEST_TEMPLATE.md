<!--
Thanks for contributing! Please fill in the sections below. Delete any that do not apply.

For security issues, do NOT use a public PR — report via https://github.com/bold-minds/mcp-synology/security/advisories/new instead.
-->

## Summary

<!-- What does this PR change, and why? One or two sentences. -->

## Type of change

- [ ] Bug fix (non-breaking)
- [ ] New feature (non-breaking)
- [ ] Breaking change
- [ ] Documentation / comments only
- [ ] CI / build / infra
- [ ] Dependency update
- [ ] Test-only change
- [ ] Security fix

## Related issue

<!-- Closes #123, or "no related issue". -->

## Changes

-
-

## Testing

- [ ] `go vet ./...` passes
- [ ] `staticcheck ./...` passes
- [ ] `go test -race ./...` passes
- [ ] `govulncheck ./...` passes
- [ ] `gosec ./...` passes
- [ ] New code has unit tests

## Security checklist

**Fill out this section if your PR touches `internal/secret/*`, `internal/dsm/client.go`, `internal/dsm/auth.go`, `internal/dsm/transport.go`, `internal/dsm/errors.go`, `cmd/mcp-synology/main.go`, or `internal/config/*`.**

- [ ] No new calls to `secret.Reveal()` (or justified in the PR description if there is one)
- [ ] No new `fmt.Errorf` / `log.Printf` / returned error that could contain a raw password, OTP, SID cookie, or device token
- [ ] Every new DSM call uses `Do()` (POST with form body) — no query-string params for credentials
- [ ] Host-lock is still effective for any new request path
- [ ] New write tools are gated behind `SYNOLOGY_ALLOW_WRITES=1`
- [ ] New destructive write tools require `confirm=true` in arguments
- [ ] A test exists that demonstrates the new code path does not leak credentials

## Breaking changes

<!-- If this PR breaks anything, describe the break and migration. -->

## Changelog entry

```
### Added / Changed / Fixed / Removed / Security

-
```
