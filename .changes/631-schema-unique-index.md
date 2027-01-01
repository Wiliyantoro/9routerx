### Fixed

- `addColumnIfMissing` restores the unique index even when the column already exists without its UNIQUE constraint.

### Verification

- `go test ./internal/db -count=1`
- `TestAddColumnIfMissingRestoresUniqueIndexOnExistingColumn`
