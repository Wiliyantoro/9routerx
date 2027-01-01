### Fixed
- Antigravity search requests refresh an expired OAuth token before the
  upstream call, matching the image and STT paths. Previously the search
  handler sent the stored token without checking expiry, so an expired
  token failed the search even though a refresh token was available.

### Verification
- `go test ./internal/handlers/media -count=1`, `go vet ./internal/handlers/media/`.
- New `TestHandleSearch_AntigravityRefreshesExpiredOAuthToken`: expired
  token + search request refreshes exactly once and upstream receives the
  fresh bearer token; it fails on the previous code (stale token, 0 refreshes).
