### Fixed

- `parkRejectedOAuthAccount` (`internal/handlers/chat/oauth_lock.go`) now classifies a rejected OAuth refresh with `providers.IsRefreshGrantDead` instead of `IsRefreshUnauthorized`, so a dead `400 invalid_grant` (xAI/grok-cli answers a revoked refresh token that way) parks the account instead of re-spending a refresh call on every request until the token endpoint rate limits the egress IP.
- The park records the actual token-endpoint status from `*providers.OAuthRefreshError` rather than a hardcoded `401`, so the dashboard's `lastError` panel shows the real rejection.

### Verification

- `oauth_lock_test.go` table: `401` parks, `400 invalid_grant` parks, `400` with an unrelated body does not, `500` does not; parked rows assert `lastError.status` equals the rejection status.
- `go test ./internal/handlers/chat/ -count=1` passes.
