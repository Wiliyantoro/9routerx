## Added
- Perplexity requests now send `X-Pplx-Integration: 9routerx` on the `perplexity` and `perplexity-agent` providers.

## Fixed
- Operator header overrides now replace registry headers case-insensitively, so an override spelled with different casing cannot leave two map entries whose wire value depends on iteration order.

## Verification
- `go test -tags=integration ./internal/integration -run TestProviderHeaderOverride -count=1` → ok
