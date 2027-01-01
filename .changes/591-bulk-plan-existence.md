### Fixed

- Bulk API key plan assignment now rejects a non-empty plan id that does not exist instead of storing a dangling reference; no key in the batch is changed when the plan is missing.

### Verification

- `go test ./internal/db -run 'TestSetApiKeyPlanBulk' -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
