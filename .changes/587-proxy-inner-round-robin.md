### Fixed

- Multi-pool proxy dispatch now advances a pool's member cursor only when that pool is actually reached. Previously every request advanced every pool, so a pool used every other request kept selecting the same member. The remaining members now also rotate from the selected member instead of restarting at index 0.

### Verification

- `go test ./internal/handlers/chat -count=1`
- `go vet ./internal/handlers/chat`
