### Fixed

- The compression analytics receipt aggregate now parenthesizes its token predicate, so the requested time window applies to both branches of the `OR` and older receipts no longer leak into windowed totals.

### Verification

- `go test ./internal/db/ -run TestCompressionAnalytics_ReceiptsHonourWindow -count=1`
- `go test ./internal/db/ -count=1`
