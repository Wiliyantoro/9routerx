### Fixed

- GCF paths now escape `>` and `\` in object keys, and the decoder splits paths on unescaped separators, so keys containing `>` round-trip instead of becoming extra nesting or colliding with nested paths.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/compression/gcf -count=1` (Windows)
- CI on Linux
