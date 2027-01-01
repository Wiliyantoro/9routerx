### Fixed

- The burn rate's cached 24h aggregate no longer mutates itself before both of its reads succeed: a failed watermark delta read used to leave the cache with an advanced cutoff, the old watermark and undercounted totals, which the next call could serve as a fresh window. The advance is accumulated in locals and installed only after the aged-out and delta reads both succeed.

### Verification

- `go test ./internal/handlers/dashboard -count=1`
- `TestBurnRateErrorLeavesCacheUnchanged` (red on the previous code: undercounted `(300, 0.4)` and an advanced cutoff after the forced read failure)
- `gofmt -l internal/handlers/dashboard/` and `go vet ./internal/handlers/dashboard/`
