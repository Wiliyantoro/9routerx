### Fixed

- The dashboard name-collision guard no longer treats a repo read error as "no
  conflict": `nameConflict` returns the error from `GetComboByName` /
  `GetModelAlias`, `guardNameCollision` answers 500, and the bulk custom-model
  save stops instead of writing unguarded.

### Verification

- `go test ./internal/handlers/dashboard -run TestGuardNameCollision -count=1`
- `go test ./internal/handlers/dashboard -count=1`
