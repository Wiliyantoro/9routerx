### Fixed
- A pinned Codex image attempt that was refused locally no longer answers an empty 200: the loop keeps the attempt's error when no earlier failure is held.

### Verification
- `go test ./internal/handlers/media -run 'TestHandleImages_Codex_PinnedFailureIsNotReportedAsSuccess' -count=1`
- `go test ./internal/handlers/media -count=1`
- `go vet ./internal/handlers/media/`
