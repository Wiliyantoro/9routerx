### Fixed

- The dashboard name-collision guard (`internal/handlers/dashboard/name_guard.go`) no longer treats a failed model-alias lookup as "no alias". `nameConflict` returns the `GetModelAlias` error and `guardNameCollision` answers `500` instead of letting the combo write proceed; the bulk save reports the line as skipped (`NAME_CHECK_FAILED`) instead of admitting it.

### Verification

- `go test ./internal/handlers/dashboard/ -run 'TestGuardNameCollision' -count=1` (new subtest closes the repo handle and fails pre-fix by returning no conflict, passes post-fix with a 500)
- `go test ./internal/handlers/dashboard/ -count=1`
- `go vet ./internal/handlers/dashboard/`
