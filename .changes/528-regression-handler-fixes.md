## Added

- Regression tests for the remaining untested handler fixes: arena completion with an empty member and an unfinished worker (#498), settings-history rollback error branches and redacted storage failures (#513), redacted storage/upstream failures on GLM reset cards (#513), and admin-only version/catalog control-plane routes (#517).

## Verification

- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/dashboard ./internal/handlers`
- `go vet ./...`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/...` → 0 issues
