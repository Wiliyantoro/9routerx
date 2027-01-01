#!/usr/bin/env bash
# 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
set -euo pipefail

# Central version bump — single source: VERSION file
#
# Usage: ./scripts/bump-version.sh 1.8.9            (stable release)
#        ./scripts/bump-version.sh 1.10.0-exp.1     (experimental release)
#
# Updates: VERSION, version.json, internal/updater/updater.go (fallback),
# CITATION.cff, Formula/routerx.rb (version line) and web/package.json.
# Dockerfile and Makefile read VERSION at build time, so they need no edit.
# GitHub releases, GHCR/Docker images and the npm package all derive from
# VERSION plus the v<version> tag, so one file moves every channel.

if [ $# -ne 1 ]; then
  echo "Usage: $0 <new-version>  e.g. $0 1.8.9  |  $0 1.10.0-exp.1"
  exit 1
fi

NEW_VER="$1"
if ! [[ "$NEW_VER" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[a-z0-9.]+)?$ ]]; then
  echo "Invalid version format: $NEW_VER (expected e.g. 1.8.9 or 1.10.0-exp.1)"
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

# A prerelease must never reach version.json: that manifest is polled by
# `9routerx update` on the stable channel, so naming an experimental build
# there offers it to every install. The release workflow refuses to run when it
# sees the two out of step; the point here is to keep them in step by default.
IS_PRERELEASE=false
if [[ "$NEW_VER" == *-* ]]; then
  IS_PRERELEASE=true
fi

echo "Bumping version to $NEW_VER ..."

# 1. VERSION file (single source)
echo -n "$NEW_VER" > VERSION
echo "  → VERSION"

# 2. version.json — the stable manifest. Left untouched for an experimental
#    bump, so it keeps advertising the newest stable release.
if [ "$IS_PRERELEASE" = true ]; then
  STABLE="$(grep -o '"latestVersion": *"[^"]*"' version.json | cut -d'"' -f4)"
  echo "  → version.json untouched (experimental build; manifest still advertises $STABLE)"
else
  # SC-02: version.json is NOT bumped here. It is the manifest every install
  # polls, and a latestVersion that moves before the release assets exist
  # advertises the new version with the previous release's URLs and digests.
  # The release workflow writes the whole manifest atomically (URLs, sha256s,
  # notes) after the binaries are uploaded, and the channel gate accepts a
  # manifest that still names the previous stable release.
  echo "  → version.json untouched (written by the release workflow after assets are final)"
fi

# 3. internal/updater/updater.go fallback
# The updater compares this against the manifest, so an experimental build must
# report its own version here — otherwise it offers itself as an update, which
# is exactly the install you just made by hand.
if grep -q 'var CurrentVersion = "' internal/updater/updater.go; then
  # Use a temp file for BSD sed compatibility
  sed -i.bak "s/var CurrentVersion = \".*\"/var CurrentVersion = \"$NEW_VER\"/" internal/updater/updater.go
  rm -f internal/updater/updater.go.bak
  echo "  → internal/updater/updater.go"
fi

# 4. Citation metadata and the web workspace version. Neither is published
#    (web/package.json is private), but a stale number there is a version a
#    reader or a build banner reports wrongly, so they track VERSION too.
if grep -q '^version: ' CITATION.cff; then
  sed -i.bak "s/^version: .*/version: $NEW_VER/" CITATION.cff
  rm -f CITATION.cff.bak
  echo "  → CITATION.cff (version)"
fi
if [ "$IS_PRERELEASE" = false ] && grep -q '^date-released: ' CITATION.cff; then
  sed -i.bak "s/^date-released: .*/date-released: \"$(date +%Y-%m-%d)\"/" CITATION.cff
  rm -f CITATION.cff.bak
  echo "  → CITATION.cff (date-released)"
fi
if grep -q '"version": ' web/package.json; then
  sed -i.bak "s/\"version\": \"[^\"]*\"/\"version\": \"$NEW_VER\"/" web/package.json
  rm -f web/package.json.bak
  echo "  → web/package.json"
fi

# 5. Formula/routerx.rb version line. Only the version string moves here;
#    the per-platform digests are written at release time from SHA256SUMS.txt
#    (and the tag must pass SC-07a's version check before assets are uploaded).
if [ -f Formula/routerx.rb ] && grep -q '^  version "[^"]*"$' Formula/routerx.rb; then
  sed -i.bak "s/^  version \"[^\"]*\"$/  version \"$NEW_VER\"/" Formula/routerx.rb
  rm -f Formula/routerx.rb.bak
  echo "  → Formula/routerx.rb (version line only)"
fi

# 6. Dockerfile fallback (optional, now reads VERSION, but keep comment in sync)
if grep -q 'ARG VERSION' Dockerfile; then
  echo "  → Dockerfile (reads VERSION at build, no hardcoded fallback needed)"
fi

echo ""
if [ "$IS_PRERELEASE" = true ]; then
  echo "Done. $NEW_VER is an EXPERIMENTAL build."
  echo "  channel:   experimental (GitHub prerelease, docker :exp)"
  echo "  next:      git add VERSION internal/updater/updater.go Formula/routerx.rb"
  echo "             git commit -m \"chore: bump to $NEW_VER\""
  echo "             git tag v$NEW_VER"
  echo ""
  echo "When it graduates, bump the stable version too — that is what moves"
  echo "version.json, :latest and the updater channel:"
  echo "  ./scripts/bump-version.sh ${NEW_VER%%-*}"
else
  echo "Done. Version is now $NEW_VER (single source: VERSION file)"
  echo "Next: git add VERSION version.json internal/updater/updater.go Formula/routerx.rb && git commit -m \"chore: bump version to $NEW_VER\" && git tag v$NEW_VER"
fi