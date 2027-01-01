### Fixed

- Hermes now receives the gateway's `/v1` endpoint instead of the bare origin, so its requests no longer 404.

### Verification

- `go test ./internal/clientconfig -count=1` (Windows)
- CI on Linux
