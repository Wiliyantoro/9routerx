### Added
- O-5: bounded the semantic cache by bytes (64 MiB total, 512 KiB per entry) with env overrides (`9ROUTERX_SEMANTIC_CACHE_MAX_BYTES`, `9ROUTERX_SEMANTIC_CACHE_MAX_ENTRY_BYTES`) and byte-aware LRU eviction.
- O-6: added a singleflight helper that collapses concurrent identical prompt-cache misses into one upstream call (non-streaming only).

### Verified already present (no code change)
- O-7: per-provider circuit breaker with closed/degraded/open/half-open states, exponential backoff capped at 8x, 1-probe half-open, and controller integration before dispatch already exist in `internal/resilience/` with `controller_test.go`, `circuitbreaker_test.go` and `resilience_wiring_test.go`. SQLite persistence of breaker state is NOT implemented; recorded as a gap rather than claimed.
- O-8: `cache_control` is already handled in `internal/translator/openai_filter.go` (preserve quirk), `internal/proxy/executor/transform.go` (per-provider strip) and usage parsing in `internal/handlers/chat/usage.go` + `internal/translator/response.go`. The task's premise that `cache_control` is absent from `internal/` is stale (150 hits in v1.5.67 baseline).

### Verification
- O-5 TDD: byte-budget tests failed with undefined `NewLRUStoreWithBytes`, then passed after implementation.
- O-6 TDD: singleflight tests failed with undefined `promptMissFlight`, then passed after implementation; stabilized with a hold window and verified 10/10 consecutive runs.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` green.
- Existing breaker and cache_control test suites green; no existing test was weakened or removed.
