#!/usr/bin/env bash
# 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
# Build 9routerx reproducibly: web assets first (embedded at compile time),
# then the binary with the version from VERSION.
#
# web/dist is gitignored, so a fresh clone has no SPA to embed and the Go build
# fails on `//go:embed dist/*`. This script rebuilds it when missing.
set -euo pipefail
cd "$(dirname "$0")"

BUN="${BUN:-$(command -v bun || true)}"
if [[ -z "${BUN}" && -x "$HOME/.bun/bin/bun" ]]; then
  # DY-04: a one-item quoted `for` list tripped ShellCheck SC2066.
  BUN="$HOME/.bun/bin/bun"
fi

if [[ ! -f web/dist/index.html ]]; then
  if [[ -z "${BUN}" ]]; then
    echo "error: web/dist missing and bun not found (set BUN=/path/to/bun)" >&2
    exit 1
  fi
  echo "==> building web assets"
  "$BUN" web/scripts/web-build.ts
fi

VERSION="$(cat VERSION)"
echo "==> building 9routerx ${VERSION}"
go build -ldflags="-s -w -X github.com/yanstd888/9routerx/internal/updater.CurrentVersion=${VERSION}" \
  -o ./9routerx ./cmd/9routerx/
echo "==> ./9routerx"
