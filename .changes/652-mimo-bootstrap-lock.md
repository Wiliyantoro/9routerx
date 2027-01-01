### Fixed

- MiMo free lane no longer serializes every request behind the JWT bootstrap: `getMimoJWT` now reads the cache under `mimoJWTMu` only, collapses concurrent bootstraps with `singleflight`, runs the fetch outside the lock, and bounds it with a 30s context timeout instead of the timeout-less `http.DefaultClient`. The shared bootstrap is detached from any single caller (`context.WithoutCancel`) so one canceled request no longer aborts the fetch for the others, while each caller can still cancel its own wait.

### Verification

- `go test ./internal/handlers/chat/ -run 'TestGetMimoJWT|TestMimo' -count=3` (new regression tests: cached JWT served during an in-flight bootstrap, stalled bootstrap times out, shared bootstrap survives a canceled caller)
- `go test ./internal/handlers/chat/ -count=1`
- `golangci-lint run ./internal/handlers/chat/...` → 0 issues
