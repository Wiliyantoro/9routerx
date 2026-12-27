# perf(providers): O(1) model membership for fallback-chain provider checks

`providerServesModel` scanned the provider's model slice per candidate during
every free-fallback chain walk; `ContainsProviderModel` replaces the scan with a
cached id-set lookup (first call builds the set from `GetProviderModels`, cached
per provider for process lifetime — the slices are assigned once at package init
and never mutated).

Behaviour unchanged; only the hot fallback path gets faster.

## Verification
- `go build ./internal/providers/ ./internal/handlers/chat/`
- `go test -count=1 ./internal/handlers/chat/ -run 'Fallback|Free'` — pass
