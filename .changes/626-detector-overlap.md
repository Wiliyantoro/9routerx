### Fixed

- `maskFindings` no longer drops a redaction and the text it covered when two detected spans overlap.

### Verification

- `go test ./internal/guardrails -count=1`
- `TestMaskFindingsKeepsTextAroundOverlappingSpans`
