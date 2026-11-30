### Changed
- Removed the retired GitHub Models free-tier row from both catalogs. `models.github.ai` was retired upstream 2026-07-30 and now answers plain-text 200; the separate `github` Copilot registry entry is untouched.
- Added ten free-tier catalog rows for ported providers with source-contract evidence: CheapLLM, PowerTokens, AMD Radeon, Pollinations Direct, Kios API, IteraCompute, Silvr, Plugsky, Outcrawl and Meta Llama API. Rows without a published token cap show `unpublished` rather than a guessed number.
- Backend seed gained five matching `FreeTierBudget` rows (cheapllm, pollinations-direct, kiosapi, iteracompute, outcrawl) so `/api/free-tier/live` tracks the tiers whose source contract publishes a cap.
- `CATALOG_CURATED_AT` moved to 2026-11-30.

### Verification
- Computed headline via `combinedSteadyMonthlyTokens()`: 1,256,400,000 (1.3B) -> 1,878,496,000 (1.9B). Pool dedup unchanged; no double-count for shared wallets.
- `bun test src scripts` 938 pass after both catalog edits.
- All quota numbers come from `freellmapi/server/src/providers/<id>.ts` / `index.ts` or `omniroute/.../meta-llama/index.ts` comments cited inline in each row; no live authenticated claims.
