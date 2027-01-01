## Fixed

- `scripts/update-formula.sh` can now regenerate `Formula/routerx.rb` straight from a `SHA256SUMS.txt` file (`--from-shasums <file> [version]`): it parses the two-space `<digest>  <asset>` lines, requires all four formula assets (darwin/linux amd64+arm64) with 64-character lowercase hex digests, and derives the release URLs from the version. The existing `version.json` mode behaves exactly as before.
