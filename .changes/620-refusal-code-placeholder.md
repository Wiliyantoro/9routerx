### Fixed

- Refusal sanitization no longer drops a fenced code block that shares a segment with a refusal sentence; the refusal prose is still removed.

### Verification

- `go test ./internal/guardrails/ -count=1`
- `TestSanitizeRefusalOutputKeepsFencedCodeSharingRefusalSegment`
