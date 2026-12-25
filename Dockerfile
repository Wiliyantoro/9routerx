# Stage 1: Build Frontend SPA
# Build on BUILDPLATFORM (native host architecture) to avoid emulating Bun under QEMU.
# Output in web/dist is static HTML/JS/CSS, architecture-agnostic, and shared across targets.
FROM --platform=$BUILDPLATFORM oven/bun:1-alpine@sha256:7e147893b5d516a55e86dddb9e2613c9ff255533f43d88ae870f5fc86e897645 AS web-builder
WORKDIR /app/web
COPY web/package.json web/bun.lock ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile
COPY web/ ./
RUN bun run build

# Stage 2: Build Go Binary with Embedded Assets
# Build on BUILDPLATFORM using Go's native cross-compiler (CGO_ENABLED=0 GOOS/GOARCH)
# instead of running the Go toolchain inside slow QEMU software emulation.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=web-builder /app/web/dist ./web/dist

# Automatic Buildx multi-platform arguments
ARG TARGETOS
ARG TARGETARCH
# Central version — single source is VERSION file (and version.json for runtime)
ARG VERSION
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    VERSION=${VERSION:-$(cat VERSION 2>/dev/null || cat version.json | sed -n 's/.*"latestVersion": *"\([^"]*\)".*/\1/p')} && \
    echo "Building version $VERSION for ${TARGETOS:-linux}/${TARGETARCH:-amd64} on $BUILDPLATFORM" && \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -buildvcs=false -ldflags="-s -w -X 'github.com/yanstd888/9routerx/internal/updater.CurrentVersion=${VERSION}'" -o 9routerx ./cmd/9routerx/

# Stage 3: Minimal runtime image for target platform
FROM alpine:3.21@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab
ARG VERSION=dev
LABEL org.opencontainers.image.title="9RouterX" \
      org.opencontainers.image.description="9RouterX is a self-hosted LLM gateway and token saver in a single Go binary that routes Claude Code, Cursor and Codex across hundreds of providers with automatic failover." \
      org.opencontainers.image.source="https://github.com/yanstd888/9routerx" \
      org.opencontainers.image.url="https://github.com/yanstd888/9routerx" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 9routerx \
    && adduser -S -D -H -u 10001 -G 9routerx 9routerx \
    && mkdir -p /data \
    && chown -R 9routerx:9routerx /data
COPY --from=builder /app/9routerx /usr/local/bin/9routerx
# SC-05: the third-party notices ship with the image, not only the release.
COPY THIRD_PARTY_LICENSES /usr/share/doc/9routerx/THIRD_PARTY_LICENSES
# M-07: the gateway never needs root; the data directory is the only writable path.
USER 9routerx:9routerx
ENV DATA_DIR=/data
EXPOSE 20128
# Probe the public /health endpoint (router.go:651) so orchestrators see a
# wedged listener; busybox wget ships with alpine, nothing extra to install.
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:20128/health || exit 1
ENTRYPOINT ["9routerx"]
