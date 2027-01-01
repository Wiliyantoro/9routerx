### Fixed
- Restrict backup artifacts to owner-only permissions: the SQLite snapshot is written into a private staging directory, set to `0600`, then published, matching the JSON export. An existing destination directory is never chmodded, a failed attempt keeps the last successful backup metadata while recording the error even if the caller's context is cancelled, only backup-owned staging output older than a day is removed, and any partial or unsecurable snapshot is deleted under a non-listed name.

### Verification
- `gofmt -l internal/backup internal/db`, `go vet ./internal/backup ./internal/db`, `go test ./internal/backup ./internal/db -count=1`, including `TestCreateBackupRestrictsPermissions` (skipped on Windows), `TestCreateBackupFailurePreservesLastSuccess`, and `TestCleanStaleStaging`.
- `go test ./internal/handlers/dashboard -run TestAutoBackupDashboardEndpoints -count=1`.
