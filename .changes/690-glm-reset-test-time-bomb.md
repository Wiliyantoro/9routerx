### Fixed

- GLM reset card tests no longer use hard-coded 2026-12-31 expiry timestamps, which turned into the past once that date passed in Beijing time and made the suite fail (and panic on `cards[1]`). Fixtures now use far-future timestamps; the parser cases that assert exact timezone conversions keep their original inputs.

### Verification

- `go test ./internal/handlers/dashboard -count=1` and `go vet ./internal/handlers/dashboard/` pass.
