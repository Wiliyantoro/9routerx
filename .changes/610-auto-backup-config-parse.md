### Fixed

- `GetAutoBackupConfig` now returns the JSON parse error when the stored auto-backup config is malformed, instead of returning defaults with a nil error and hiding the corruption from callers.

### Verification

- `go test ./internal/db/ -run TestGetAutoBackupConfigReturnsParseError -count=1`
- `go test ./internal/db/ ./internal/handlers/dashboard/ ./internal/backup/ -count=1`
