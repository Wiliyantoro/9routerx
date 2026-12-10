---
bump: patch
---

feat(providers): venice-free keyless webchat lane (from xrouter)

A new free provider, venice-free, talking to Venice's outerface endpoint
(https://outerface.venice.ai/api/inference/chat) the way xrouter's venice
executor does (MIT, attributed in the file header), but dialing through
9RouterX's own tlsstealth stack instead of a wreq port.

- The executor mints an anonymous client-attestation token (a batch of 5,
  cached until 60s before expiry) and sends it as
  x-venice-client-attestation; a 401/403 retries once with a fresh token.
- OpenAI messages are flattened to outerface's prompt shape (system turns
  become systemPrompt, tool results and assistant tool calls become text),
  and the line-JSON answer stream is converted to OpenAI SSE or aggregated.
- The provider is a free, no-auth catalog entry with its own model list; the
  existing apikey "venice" provider is untouched.
- Off by default: VENICE_FREE_ENABLED=true enables the lane (the same gate
  shape as the other unofficial lanes).

Verified live 2026-12-11: mint answered 200 with 5 tokens and a chat request
answered 200 with {"kind":"content","content":"OK"} through tlsstealth
(chrome_146/windows).
