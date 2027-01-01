### Fixed

- The fair-share ledger now rolls its 12 five-minute buckets as a ring. Crossing one bucket boundary no longer zeroes the whole rolling window, so `Share()` keeps earlier traffic for a full 60 minutes and only drops it once the window has elapsed.

### Verification

- `go test ./internal/fairshare -count=3`
- `go vet ./internal/fairshare`
