### Fixed

- The doctor database check now fails when `PRAGMA quick_check` errors or reports corruption, and reports the actual journal mode instead of a hardcoded WAL claim.

### Verification

- `go test ./internal/handlers/dashboard/ -count=1`
- `TestCheckDatabaseFailsOnCorruption`
- `TestDoctorDatabaseReportsActualJournalMode`
