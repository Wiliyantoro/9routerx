---
bump: patch
---

fix(media): send the full OpenCode fingerprint on the systemone lane and rotate the session on a free-tier 429

The media/systemone forwarder for opencode only set `x-opencode-session`, so the
inference gate refused the probe 403 (`x-opencode-session-id`, `x-session-affinity`
and `x-session-id` disagreed with it) on a healthy model. It now forwards every
header `BuildOpenCodeHeaders` produces (mirrors, `b3`, `traceparent`,
`x-opencode-project: global`), the same shape the chat lane sends.

It also had no retry: once the stable session's free-tier budget was spent, every
opencode media/systemone probe answered 429 `FreeUsageLimitError` until the idle
TTL recycled the session. The lane now rotates the session and replays once, and
retires the fresh session if it is refused too, mirroring
`forwardOpenCodeRotatingWithExpiry` on the chat lane.
