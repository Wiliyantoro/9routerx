## Fixed
- A gemini-web session whose TLS client could not be built is no longer cached
  with a nil client: the next turn retries the build, and requests report
  "TLS client unavailable" instead of dereferencing nil.
- Cached gemini-web sessions are scoped by egress as well as credential and
  origin. The direct dashboard quota path can no longer publish a session that
  a proxied chat turn then adopts, sending its traffic out the wrong route, and
  the cookie jar is shared across those egress sessions so a rotated session
  timestamp is not lost.
- A rotating proxy pool or strict-proxy client is refused instead of dialing
  direct: one cached TLS stack cannot follow the pool's per-request member.
- The quota path no longer caches a nil TLS client and calls the guarded
  `doStealth`, so a failed build returns an error instead of panicking.

## Verification
- `TestGeminiWebSessionWithoutStealthReportsError`,
  `TestGeminiWebSessionsAreScopedByEgress`, `TestGeminiWebSessionsShareCookiesAcrossEgress`,
  `TestGeminiWebRefusesARotatingPoolClient`
