### Fixed

- The shared browser download no longer inherits the first caller's cancellation: a cancelled account can no longer leave every later account with a memoized context error.

### Verification

- `go test ./internal/browserfetch -count=1` (Windows)
- CI on Linux
