# perf(providers): O(1) model membership for fallback-chain provider checks

## Changed
- `providerServesModel` scanned the provider's model slice per candidate during every free-fallback chain walk; `ContainsProviderModel` replaces the scan with a cached id-set lookup. Static providers keep the cached set for the process lifetime; `commandcode-goat`/`cmc-goat` bypass the cache because their feed snapshot can change at runtime.

## Verification
- `go build ./internal/providers/ ./internal/handlers/chat/`
- `go test -count=1 ./internal/providers/ -run 'ContainsProviderModel|ProviderModelsNoDuplicate'`
- `go test -count=1 ./internal/handlers/chat/ -run 'Fallback|Free'`
