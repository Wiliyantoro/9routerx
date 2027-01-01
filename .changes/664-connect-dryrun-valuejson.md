### Fixed

- Connect dry-runs no longer echo structured (`ValueJSON`) edit values. A container can embed credentials, including provider keys already on disk (droid merges the user's other entries), and the top-level key path is not a redaction boundary for nested fields.

### Verification

- `go test ./internal/handlers/dashboard -run TestHandleConnectClientDryRunStructuredValue -count=1`
- `go test ./internal/handlers/dashboard -count=1`
