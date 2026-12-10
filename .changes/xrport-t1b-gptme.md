---
bump: patch
---

feat(providers): gptme keyless free lane

GPT.me (gpt.me) is a keyless free lane: the public endpoint answers without a
user key, returning OpenAI-style SSE. Registered as a Free-category provider
with no auth.

- executor/gptme.go: resolves model aliases (default gpt-6-luna; gpt-6-sol is
  refused with a clear message rather than silently swapped), merges
  consecutive same-role turns while keeping image parts, sends
  {model,role,messages} with the browser UA, and forwards/aggregates the SSE.
- registry + endpoint + capabilities; counts move 397 -> 398 (free 9 -> 10).

The endpoint/roster are from xrouter's reverse-engineered executor; live
verification of the current endpoints is noted in the PR.
