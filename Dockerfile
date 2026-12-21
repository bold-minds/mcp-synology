# syntax=docker/dockerfile:1.6
#
# Two-stage build: compile with the Go toolchain, then drop the binary into a
# distroless image. The final image has no shell, no package manager, and runs
# as a non-root user. It talks over stdio only; no ports are exposed.
#
# Both FROM lines are pinned to content-addressable digests so an upstream tag
# rewrite cannot silently change the base image. Dependabot tracks digest
# updates (see .github/dependabot.yml).

FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags "-s -w -X main.Version=${VERSION}" \
    -o /out/mcp-synology ./cmd/mcp-synology

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/mcp-synology /usr/local/bin/mcp-synology
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/mcp-synology"]
