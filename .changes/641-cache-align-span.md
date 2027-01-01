### Fixed

- Cache alignment now splices the sorted tools array at the top-level JSON value span recorded during decoding, so pretty-printed, HTML-escaped and repeated-looking bodies are handled without rewriting unrelated bytes.

### Verification

- `go test ./internal/handlers/chat -count=1`
- `TestCacheAlignToolsPreservesHTMLAndPrettyFormatting`
