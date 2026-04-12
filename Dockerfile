# syntax=docker/dockerfile:1.6
FROM golang:1.26-alpine AS build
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

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/mcp-synology /usr/local/bin/mcp-synology
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/mcp-synology"]
