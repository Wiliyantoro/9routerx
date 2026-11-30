### Added
- Added `TestFreeTierCatalogGuards` (G-1/G-2) that reads a JSON fixture generated from `web/src/lib/freeTierCatalog.ts` and asserts every `providerId` resolves in `KnownProviders`, and that a `providerId` may repeat only within one `poolKey`. This stops a catalog row from rendering a live counter that can never move, and stops headline double-counting.

### Verification
- Mutation proof (G-3): injecting a fixture row with `providerId: "this-provider-does-not-exist"` made the guard fail with `free-tier row ... has no KnownProviders entry`; restoring the fixture returned it to green.
- `go vet ./...` and `go test ./internal/... -count=1` green.
