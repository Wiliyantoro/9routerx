### Fixed

- `securitylog.Recorder.Close` is now idempotent and safe to call concurrently instead of panicking on a double channel close.

### Verification

- `go test ./internal/securitylog/ -count=1`
- `TestRecorderCloseIsIdempotentUnderConcurrency`
