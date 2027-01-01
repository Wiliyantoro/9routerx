### Fixed

- `internal/handlers/chat/gemini_handler.go`: a rotated OAuth access/refresh token that could not be written back is no longer reported as a successful refresh. The exchange has already spent the single-use refresh token, so a swallowed `UpdateConnectionData` error left the connection row holding a dead token and the connection could never refresh again. All three write-back sites (lazy refresh, forced custom refresh, forced standard OAuth2 fallback) now go through `persistRefreshedConnection`, which logs the connection id and returns the error instead of a fake success; no blind retry, the operator re-authenticates.
- `internal/handlers/chat/gemini_oauth_persist_test.go`: regression test that aborts every `providerConnections` UPDATE with a SQLite trigger and asserts each path reports the persist failure.

### Verification

- `gofmt -l internal/handlers/chat/gemini_handler.go internal/handlers/chat/gemini_oauth_persist_test.go` → empty.
- `HOME=$(mktemp -d) ROUTERX_BLOCK_NET=1 go test ./internal/handlers/chat/ -run TestOAuthRefreshReportsPersistFailure -count=1 -v` → PASS (3/3 subtests); fails all three on `origin/main`.
- `HOME=$(mktemp -d) ROUTERX_BLOCK_NET=1 go test ./internal/handlers/chat/ -count=1` → `ok github.com/yanstd888/9routerx/internal/handlers/chat 123.753s`.
- `go vet ./internal/handlers/chat/` → clean.
- `GOEXPERIMENT='' golangci-lint run --timeout 10m ./internal/handlers/chat/...` → `0 issues.`
