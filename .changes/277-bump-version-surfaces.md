## Changed
- `scripts/bump-version.sh` now also updates `CITATION.cff` (`version`, and
  `date-released` for a stable bump) and `web/package.json`, the last two
  surfaces that still carried an old number by hand: the citation said 1.8.0
  while the release was 1.8.3, and the web workspace said 1.5.69.

## Verification
- Every other channel already derives from the same source, so nothing else
  needed a second number: GitHub releases and the npm package read the
  `v<version>` tag, and the GHCR/Docker image reads the `VERSION` file at
  build time (`Dockerfile` `ARG VERSION`).
- `./scripts/bump-version.sh 1.8.3` on a clean tree rewrites only
  `CITATION.cff` and `web/package.json` (the rest were already 1.8.3).
