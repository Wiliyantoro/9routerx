### Fixed

- A stale vendor reset time no longer produces a budget window that ends before now: the grid estimate is signed, so the window always contains the current instant.

### Verification

- `go test ./internal/budget -count=1` (Windows)
- CI on Linux
