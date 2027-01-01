## Fixed

- `scripts/bump-version.sh` now moves the `version` line in `Formula/routerx.rb` along with VERSION, CITATION.cff, the updater fallback and web/package.json (only the version string; per-platform digests stay a release-time concern). The `version.json` SC-02 block is untouched, and the final `git add` hints list the formula too.
