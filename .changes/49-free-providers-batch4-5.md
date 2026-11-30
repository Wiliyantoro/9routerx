### Added
- Ported three upstream-9Router gaps: `deeprelay`, `opendesign-go` and `qwencloud`. All are OpenAI-compatible chat lanes with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `qwencloud` uses the `qwencloudapi.com` host and stays distinct from the existing `qwen-cloud-token-plan` (aliyuncs.com) lane.
- Registered five dynamic voice lanes from FreeLLMAPI as media-only catalog rows: `rime`, `speechflow`, `typecast`, `freetts`, `roboflow`. Their endpoints and credentials are user-supplied per connection, so no hardcoded chat wire or executor was added. Dedicated native executors remain a separate architecture task outside this port.

### Verification
- `TestFreeProvidersBatch4And5` written first and observed red (all eight ids missing), then green after implementation. The test also pins that `qwencloud` and `qwen-cloud-token-plan` keep different BaseURLs.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass.
- Wire URLs taken from `decolua/9router` `open-sse/providers/registry/<id>.js` and `freellmapi/server/src/providers/<id>.ts` / `voice-gateways.ts`; no live credentials used.
