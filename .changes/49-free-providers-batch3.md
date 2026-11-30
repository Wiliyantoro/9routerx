### Added
- Ported fifteen batch-3 providers from FreeLLMAPI: `gizmo`, `nabh`, `nutrient`, `experiential`, `septor`, `apinex`, `blaze`, `plugsky`, `serpsearch`, `outcrawl`, `varosity`, `apify`, `speechify`, `sail`, and `jamai`.
- Eight OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. Plugsky was DOWN-RECHECK'd: `https://plugsky.com` answers 200 from this runner, so it is included.
- `serpsearch` and `outcrawl` are search-only lanes (`SearchURL` set, no chat executor); `varosity`, `apify` and `speechify` are media-only catalog rows. `sail` (Responses polling) and `jamai` (project:token credential) stay hidden until dedicated executors exist.
- Placeholder artwork ships for all fifteen ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch3` written first and observed red (all ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.
