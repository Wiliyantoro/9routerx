## Fixed
- Response caches no longer leak across callers or grow without bound: the exact-prompt cache key now includes API key and session, both cache lanes share one capture and respect the outbound-policy guard, truncated streams are never stored as complete answers, the live-catalog, voice, usage-totals and dashboard caches are bounded and clamped, and cached quota/model maps are copied on read.

## Verification
- Review follow-ups: the passthrough stream lane caches only when it saw the `[DONE]` terminator; quota-map cloning now happens under the lock that guards the shared map; an oversized `staleMs` is rejected with 400 instead of silently deleting a shorter age; the cache-hit totals cache is keyed by the usage row-id change token captured before the query, so same-second inserts invalidate it; unpinned live-catalog keys include the credential generation.
- New Go regression tests in `internal/handlers/chat`, `internal/handlers/media` and `internal/handlers/dashboard` (scoping, cross-key miss, outbound-policy skip, truncation refusal, key hashing, eviction, copy-on-read, staleMs/pagination clamping, same-second usage invalidation, terminator-gated stream caching).
- `go test ./...` with an isolated HOME and `ROUTERX_BLOCK_NET=1`; `go vet ./...`; `golangci-lint --new-from-rev=origin/main`; gosec ratchet unchanged.
