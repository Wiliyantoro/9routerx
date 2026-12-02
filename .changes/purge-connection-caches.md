## Fixed
- BP-2 (antigravity caches not purged on connection delete): HandleDeleteConnection now calls ClearAntigravityQuotaCacheFor(id), which drops the target connection's cached quota map, roster, last-refresh timestamp, weekly timestamp, in-flight barrier, and all strike/strike-block entries keyed by that id. A recreated connection with the same id can no longer inherit a stale quota reading or 15m strike block. Other connections are untouched.
- BP-3 (projectNoCache never evicted): expired entries are now deleted on load, and deleting a connection evicts its cached "no project" verdict via EvictProjectNoCache. The map no longer grows slowly across connection churn.
- BP-4 (lifetime quota SUM per request): quotaCheck now serves a very short-TTL cached total keyed by apiKeyID plus the key's reset mark, so repeated checks inside the TTL cost one cached read instead of a history SUM. The ledger invalidates the cache after every usage insert, and a reset produces a new mark, so a fresh spend or a window reset is always observed.
- BP-1 (stall regime not wired): call sites now resolve the provider's free regime and use the 120s free-tier stall budget instead of holding a slot for the 6-minute default.

## Not changed
- BP-4 intentionally keeps the existing covering indexes and plan-pinned tests; no covering index or plan test was altered.
- The "running counter on ledger insert" option was not taken (owner note: hot write path).

## Verification
- Red-first: TestClearAntigravityQuotaCacheFor_PurgesOnlyTarget, TestProjectProbeCached_EvictsExpired, TestEvictProjectNoCache, TestTokenUsageCache_HitWithinTTLCountsOneQuery, TestTokenUsageCache_InvalidateAfterSpend, TestQuotaCheck_RejectsAfterSpendInvalidation, TestResolveStallTimeoutForProviderModel_FreeWiring all failed before the fix and pass after.
- Regression the tests caught: the first cache version served a stale pre-spend total (fullstack 403 test went 200). Fixed with the ledger-insert invalidation hook.
- Full local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run lint, bun run build all PASS.
