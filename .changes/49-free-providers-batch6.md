### Added
- Ported eight OmniRoute free API gateways: `x5lab`, `maxai`, `chat-oripe`, `meta-llama`, `inner-ai`, `twinmind`, `promptql` and `deepai`.
- Four OpenAI-compatible chat lanes (`x5lab`, `maxai`, `chat-oripe`, `meta-llama`) are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors.
- `inner-ai`, `twinmind` and `promptql` need dedicated wire executors beyond OpenAI chat and stay hidden as catalog metadata. `deepai` is an image-only lane (`text2img`) with no chat executor.

### Verification
- `TestFreeProvidersBatch6` written first and observed red (all eight ids missing), then green after implementation. It also pins that `monsterapi` stays unported because `api.monsterapi.ai` does not resolve from this runner (UNVERIFIED, documented rather than ported blind).
- Provider count probe: `len(KnownProviders)` = 394 (baseline 340 + 54 ported, including dynamic voice lanes). Executor registrations rose from 282 to 317 (35 chat lanes).
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs taken from `cheaper-inference/OmniRoute` `open-sse/config/providers/registry/<id>/index.ts` at `release/v3.8.55`; no live credentials used.
