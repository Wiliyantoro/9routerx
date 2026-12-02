## Fixed
- WB-1/WB-2/WB-3: WorkBuddy requests now carry the Tencent gateway's full chat compliance layer, ported from OmniRoute release/v3.8.55 (pin b3a95db, open-sse/utils/workbuddyGateway.ts + providerHeaderProfiles.ts + registry/workbuddy/index.ts).
  - The chat header profile gains the required `X-Agent-Intent: craft` / `X-Agent-Purpose: conversation` / `X-Agent-Type: main` trio that the gateway gates every chat route on (error 11128).
  - Conversation/turn tracking headers are set: `X-Conversation-Message-ID` = `X-Request-ID` per request (32 hex), `X-Conversation-Request-ID` stable per unanswered turn, `X-Conversation-ID` stable per conversation, both salted-sha256 and never overwriting a caller-provided value.
  - The body is normalized before it leaves the gateway: `max_completion_tokens` folded to `max_tokens`, `developer` role folded to `system`, `x-anthropic-billing-header:` stripped, system-first injection, Gemini turn alignment (11153), tool-name/parameters fitting and `tool_choice` sanitization (11133), and the anti-ban string replacements that rewrite competitor client names (11128).

## Verification
- New fixture tests in internal/proxy/executor/workbuddy_gateway_test.go, red first then green: required trio + client headers, conversation headers shape/stability, probe body system-first + stream forced, turn alignment (11153), invalid tool name fitting (11133), tool_choice=none dropping tools, anti-ban replacements, billing-header strip.
- Existing TestWorkbuddyUpstreamStreamPreservesDownstreamMode still passes (force stream unchanged).
- Local gates: go build ./..., go vet ./..., go test ./..., bun test src (928 pass), bun run lint (0/0) all PASS.
