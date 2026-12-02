## Fixed
- W-5a: WorkBuddy Sync Models now populates Available Models. The sync path only called RetainLiveModels (which clears deprecation marks) and never created rows, so a successful sync returned synced=1 with the panel still empty — a silent dead end, because WorkBuddy is a PassthroughModels provider with no built-in list. The live roster is now upserted as custom-model rows in the exact shape the dashboard's bulk save writes, and the response reports how many were added. Providers with a curated catalog are unchanged: RetainLiveModels only, so a sync never widens a curated list.
- W-5b: the dashboard refetches the custom-model list after a successful sync and shows "Synced N models" / the deprecation-revival message, instead of leaving the panel stale with no feedback.

## Verification
- Red-first: TestSyncWorkbuddyCreatesCustomRows failed before the upsert (added=0); TestSyncWorkbuddySecondSyncRemovesRows failed before it (rows never created). Both pass after.
- The second test pins that a model dropping off the live roster is deprecated, not deleted.
- Full local gates: go vet ./..., go test ./... -count=1, bun test src (926 pass), bun run build, bun run lint (0/0).
