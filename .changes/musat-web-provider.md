---
bump: patch
---

feat(providers): musat-web provider for muse.ai web sessions (opt-in)

A new web-cookie provider `musat-web` reaches muse.ai through the operator's
own session cookies. It is double-gated and OFF by default: ENABLE_WEB_EXECUTORS
(global) plus MUSE_WEB_ENABLED (this provider, or the dashboard toggle), with
MUSE_WEB_ENABLED=false as the kill-switch.

- providers: registry entry (website, auth hint, notice), KnownProviders
  endpoint, "musat" alias, minimal capabilities.
- executor `ForwardMusatWeb` (musat_web.go): cookie parsing (bare value or full
  DevTools line), /api/session rotation with a 10-minute cache, HATCH VM wake.
  Session mode validates the cookie and reports VM status. Browser UI-driving
  mode answers 501 until the HATCH chat protocol is mapped from a live page.
- web_gate.go: MusatWebEnabled / CheckMusatWebAllowed alongside the claude-web
  pattern.
- webexec status + dashboard label; settings field; README env documentation.

The provider total moves 396 -> 397 (webCookie 12 -> 13) via providercount.
