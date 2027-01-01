### Fixed
- Daily-cost admission now reserves the remaining headroom for requests that
  cannot be priced (unpriced model, malformed or oversized body). Previously
  they skipped the in-flight reservation, so a concurrent burst overshot the
  daily cap. At most one such request runs per key at a time.

### Verification
- Added `TestDailyCostLimitReservesZeroEstimate`; against the old code the
  second concurrent request returns 200 instead of 429.
- `go test ./internal/middleware -count=1` and
  `go vet ./internal/middleware/` pass.
