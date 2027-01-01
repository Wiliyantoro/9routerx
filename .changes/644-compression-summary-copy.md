### Fixed

- The compression analytics summary cache now returns a deep snapshot of its maps and slices, so a caller mutating request metadata or a breakdown cannot race with other reads or leak into later responses. The unused raw period parameter is gone.

### Verification

- `go test ./internal/db ./internal/handlers/dashboard -count=1`
- `TestCompressionAnalyticsSummaryCachedReturnsSnapshot`
