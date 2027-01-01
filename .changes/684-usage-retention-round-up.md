### Fixed
- Usage-retention `before` cutoffs now round the day window up instead of down, which removes the excess deletion caused by truncating partial days (a date-only cutoff lost most of a day). It does not change the pre-existing gap between the cutoff calculation and the prune lock, so rows newer than the requested instant can still be pruned by a few seconds.

### Verification
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...`
