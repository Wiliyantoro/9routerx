## Fixed
- The site and SEO copy no longer carry frozen free-count literals (227 / 248 /
  29 free-tier / 35 providers / 34 OAuth / 32 free). Free models, providers and
  keyless counts are now derived from internal/providers/freemodels.go by the
  generator, so the published pages cannot drift from the real catalog.
- site/llms.txt line 3 corrected to the derived values (245 models, 37
  providers, 24 keyless, 35 OAuth, 31 free).

## Added
- TestFreeCountClaimsMatchCatalogSource (tools/sitegen): asserts the rendered
  homepage and the SEO copy carry source-derived counts and rejects any stale
  literal. Red first, green after the derive.

## Verification
- go test ./tools/sitegen/... green.
- Grep stale gate: 0 hits after the fix (was 9 on v1.5.73).
