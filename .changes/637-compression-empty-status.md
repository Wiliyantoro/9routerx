### Fixed

- Response compression no longer panics when a handler finishes without writing a header or body; an empty response defaults to status 200.

### Verification

- `go test ./internal/middleware -count=1`
- `TestResponseCompressionEmptyHandlerWrites200`
