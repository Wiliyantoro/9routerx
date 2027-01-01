### Fixed

- Streamed SSE frame remapping now writes a replacement once at a frame boundary instead of duplicating it across adjacent frames.

### Verification

- `go test ./internal/guardrails/ -count=1`
- `TestRemapPlacesReplacementOnce`
