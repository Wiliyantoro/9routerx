### Fixed

- The cached compression analytics summary is returned as a per-caller snapshot, so request handlers can no longer mutate the shared cached entry or race on its `Period` field.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/db -run TestCompressionAnalyticsSummaryCached -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/db`

