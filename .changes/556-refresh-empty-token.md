### Reject refresh responses without an access token

- `RefreshToken` now returns `refresh returned no access_token` when a 200 response omits `access_token` (or leaves it empty), instead of returning an unusable empty bearer token with no error.
- Verified with `gofmt -l internal/auth`, `go vet ./internal/auth`, and `go test ./internal/auth -count=1`.
