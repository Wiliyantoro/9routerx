---
bump: patch
---

feat(guardrails): refusal shield (ported from xrouter)

A sentence-level refusal / soft-pivot filter, ported from xrouter's
open-sse/rtk/refusalShield.js (MIT, attributed in the file header).

- The 38-pattern matcher table is the upstream one (decoded from its split-share
  form), including the Indonesian patterns.
- SanitizeRefusalOutput strips refusal sentences from a full buffer while never
  touching fenced code, and falls back to a direct-answer line when the whole
  buffer was a refusal.
- maxRefusalSegment (320) keeps long technical prose that merely quotes a
  decline phrase.
- Two-way test: pure refusal replaced, mixed buffer keeps the real answer,
  long technical segment preserved, fenced code untouched, id refusal detected.

Wiring into the streaming path (ApplyOutbound) and the `refusalScrubEnabled`
setting follows.
