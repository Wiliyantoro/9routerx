# Restore the session revocation floor safely

## Fixed

- `ProvideRouter` no longer ignores a settings read failure when restoring `sessionRevokedBefore`: an unreadable row or an unusable value now fails closed by invalidating existing sessions instead of silently keeping them valid.
- Settings numbers are decoded tolerantly (`float64`, integer types and `json.Number`), while fractional, non-finite, negative or non-numeric values are rejected.
- A missing value still means "no revocation active" and does not log anyone out.

## Verification

- `gofmt -l internal/app`
- `go vet ./internal/app`
- `go test ./internal/app -count=1`
