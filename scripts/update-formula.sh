#!/usr/bin/env bash
# 9RouterX — regenerate Formula/routerx.rb from version.json or SHA256SUMS.txt (SC-07).
# Usage: ./scripts/update-formula.sh [version]
#        ./scripts/update-formula.sh --from-shasums SHA256SUMS.txt [version]
set -euo pipefail
cd "$(dirname "$0")/.."

FROM_SHASUMS=""
if [ "${1:-}" = "--from-shasums" ]; then
  if [ $# -lt 2 ]; then
    echo "::error::usage: $0 --from-shasums <SHA256SUMS.txt> [version]" >&2
    exit 1
  fi
  FROM_SHASUMS="$2"
  shift 2
fi

VERSION="${1:-$(cat VERSION)}"

asset_name() {
  case "$1" in
    darwin_amd64) echo "9routerx-darwin-amd64" ;;
    darwin_arm64) echo "9routerx-darwin-arm64" ;;
    linux_amd64) echo "9routerx-linux-amd64" ;;
    linux_arm64) echo "9routerx-linux-arm64" ;;
    *) echo "::error::unknown formula platform key: $1" >&2; return 1 ;;
  esac
}

if [ -n "$FROM_SHASUMS" ]; then
  if [ ! -f "$FROM_SHASUMS" ]; then
    echo "::error::SHA256SUMS file not found: $FROM_SHASUMS" >&2
    exit 1
  fi
  # sha256sum writes "<64 hex>  <asset>" (two spaces; binary mode uses " *").
  # Parse the separator literally instead of splitting on whitespace so a
  # binary-mode line can never be mistaken for a plain digest entry.
  digest_of() {
    awk -v asset="$1" '
      length($0) >= 67 && substr($0, 65, 2) == "  " && substr($0, 67) == asset {
        print substr($0, 1, 64)
        exit
      }
    ' "$FROM_SHASUMS"
  }
  for key in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64; do
    asset="$(asset_name "$key")"
    digest="$(digest_of "$asset")"
    if [ -z "$digest" ]; then
      echo "::error::SHA256SUMS file has no digest for $asset" >&2
      exit 1
    fi
    if ! [[ "$digest" =~ ^[0-9a-f]{64}$ ]]; then
      echo "::error::digest for $asset is not 64 lowercase hex characters: $digest" >&2
      exit 1
    fi
  done
  url() { printf 'https://github.com/yanstd888/9routerx/releases/download/v%s/%s' "$VERSION" "$(asset_name "$1")"; }
  sha() { digest_of "$(asset_name "$1")"; }
else
  command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }
  if ! grep -q "\"latestVersion\": \"$VERSION\"" version.json; then
    echo "version.json does not advertise $VERSION; run this after the manifest is published" >&2
    exit 1
  fi
  url() { jq -r --arg k "$1" '.downloadUrls[$k]' version.json; }
  sha() { jq -r --arg k "$1" '.sha256s[$k]' version.json; }
fi
cat > Formula/routerx.rb <<EOF
class Routerx < Formula
  desc "Self-hosted LLM gateway and token saver in a single Go binary"
  homepage "https://github.com/yanstd888/9routerx"
  version "$VERSION"
  license "MIT"

  on_macos do
    on_intel do
      url "$(url darwin_amd64)"
      sha256 "$(sha darwin_amd64)"
    end

    on_arm do
      url "$(url darwin_arm64)"
      sha256 "$(sha darwin_arm64)"
    end
  end

  on_linux do
    on_intel do
      url "$(url linux_amd64)"
      sha256 "$(sha linux_amd64)"
    end

    on_arm do
      url "$(url linux_arm64)"
      sha256 "$(sha linux_arm64)"
    end
  end

  def install
    bin.install "9routerx"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/9routerx version")
  end
end
EOF
echo "Formula/routerx.rb updated to $VERSION"
