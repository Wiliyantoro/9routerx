### Fixed

- DeepSeek sign-in detection now requires a string `Runtime.evaluate` result and rejects a bare `null`, so an anonymous page is no longer treated as signed in.

### Verification

- `go test ./internal/browserlogin -count=1` (Windows)
- CI on Linux
