### Fixed

- `ClearAuditLogsBefore` normalizes the cutoff to UTC before comparing it with stored timestamps and rejects a cutoff in the future, which previously deleted the whole audit table.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/db -count=1` (Windows)
- CI on Linux
