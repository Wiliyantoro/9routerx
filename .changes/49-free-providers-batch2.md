### Added
- Ported sixteen mid-capacity gateways from FreeLLMAPI: `blockrun`, `inferbase`, `kenari`, `kiosapi`, `llmtr`, `lucidity`, `meldport`, `novai`, `silvr`, `waterfall`, `iteracompute`, `dreamprompting`, `simplellm`, `zro`, `clod`, and `aclide`.
- Fifteen OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `aclide` speaks the OpenAI Responses wire and stays hidden until a Responses executor exists.
- Placeholder artwork ships for all sixteen ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch2` written first and observed red (all sixteen ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.
