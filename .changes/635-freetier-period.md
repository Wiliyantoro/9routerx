### Fixed

- Free-tier period resets now compare against a dedicated `periodStart` stamp instead of `lastUpdated`, so usage recorded after a period boundary cannot mask the rollover.

### Verification

- `go test ./internal/db -count=1`
- `TestIncrementDoesNotMaskFreeTierRollover`
