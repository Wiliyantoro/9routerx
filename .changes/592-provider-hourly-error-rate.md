### Fixed

- Provider hourly error rates now treat the current `ok` success status as success instead of counting it as an error; the predicate matches the rest of the usage queries (`status NOT IN ('ok', 'success')`).

### Verification

- `go test ./internal/db -run 'TestGetProviderHourlyErrorRatesAggregation' -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
