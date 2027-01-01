### Fixed
- Pinned Codex STT attempts now report their failure instead of returning an empty 200 when the probe policy keeps a previous failure.

### Verification
- `TestHandleCodexSTTFailureIsNotReportedAsSuccess`: a failing pinned connection returns 502 with the failure reason.
- `go test ./internal/handlers/media -count=1` and `go vet ./internal/handlers/media/`.
