### Fixed

- PATCH `/api/settings/auto-backup` returns the configuration read error with 500 instead of applying the patch to defaults and overwriting the stored destination, remote credentials and retention.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/handlers/dashboard -run TestAutoBackup -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/handlers/dashboard`

