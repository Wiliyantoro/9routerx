## Fixed
- X-1: the freepi "suggested models" lane works. The registry ships a ModelsFetcher of Type "freepi" pointing at /client-version, but HandleSuggestedModels had no case for it, so the dashboard silently got an empty list. Added a `freepi` filter that reads the {models:[{id,free}]} shape and keeps only free==true rows, failing soft to an empty list on a payload with no models array.
- X-2: a freepi connection no longer stores a refresh_token it cannot use. FreePI device tokens last ~15 minutes and no refresher is registered, so a stored refresh_token made the background loop select the connection every tick and fail "no OAuth refresher for: freepi". The connection is now access-only and carries a re-login hint, so the honest state is visible instead of a per-tick error.
- X-3 is covered by X-1: the free lane now reads the live client-version roster, so a model the service stopped serving (deepseek-v4-flash) simply stops appearing.

## Verification
- Red-first: TestSuggestedModelsFreepiFree and TestSuggestedModelsFreepiNoModelsFailsSoft failed before the filter arm ("Unknown filter type"); pass after.
- X-2: TestFreepiDeviceFlowHandler now asserts the persisted connection has no refreshToken and carries accessTokenOnly + reloginRequired.
- Local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run build, bun run lint all PASS.
