## Fixed
- BP-5: documented the three undocumented operator env knobs plus four secondary ones in README ("Optional runtime environment") and wiki/operations.md ("Optional runtime environment"): SEMANTIC_CACHE_MAX_BYTES (64MiB), SEMANTIC_CACHE_MAX_ENTRY_BYTES (512KiB), STREAM_STALL_TIMEOUT_MS (360000 = 6m, with the 9ROUTERX_/NINEROUTER_ legacy spellings and the 120s free-tier budget), SEAT_ATTEMPT_BUDGET_MS (0 = policy default), plus ROUTE_HEADERS, URL, SERVICE_BACKEND.
- BP-6: five conditional-only components in App.svelte (AddProviderFromLinkModal, ImportProviderModal, OAuthCallbackView, WebhookTargetsView, PlansView) and the two analytics sub-views (CacheAnalyticsView, CompressionAnalyticsView) are now dynamically imported, so they no longer inflate the first-load bundle.

## Verification
- No Go tests (docs only for BP-5); gate = the env table is present in both files.
- bun run lint 0/0; bun test src 928 pass; bun run build PASS; svelte-check back at the 63-error baseline (was 67 after the first conversion pass because the analytics await blocks were missing their markup).
