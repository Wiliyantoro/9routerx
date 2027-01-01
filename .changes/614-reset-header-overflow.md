### Fixed

- Clamp overflowing `Retry-After` / `x-ratelimit-reset` delta-seconds to `math.MaxInt64` instead of wrapping to a negative duration.

### Verification

- `go test ./internal/freeresilience/ -count=1`
- `TestResetHeaderDuration_ClampsOverflow`
