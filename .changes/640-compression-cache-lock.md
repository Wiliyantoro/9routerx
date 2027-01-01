### Fixed

- The compression analytics summary cache no longer holds its mutex while building a summary, so a slow window cannot block requests for other windows.

### Verification

- `go test ./internal/db -count=1`
- `TestCompressionSummaryCacheDoesNotHoldLockDuringBuild`
