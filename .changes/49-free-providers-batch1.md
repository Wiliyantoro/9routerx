### Added
- Ported six high-capacity providers from FreeLLMAPI: `cheapllm`, `powertokens`, `radeon`, `pollinations-direct`, `moondream`, and `puter`.
- Five OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `pollinations-direct` uses the official `gen.pollinations.ai` endpoint and leaves the existing `g4f-pollinations` lane untouched.
- `puter` is registered as hidden: its native `/drivers/call` protocol needs a dedicated executor, so it is not advertized as a chat lane until that exists. Placeholder artwork ships for all six ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch1` written first and observed red (all six ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.
