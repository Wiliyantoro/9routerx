---
bump: patch
---

feat(proxypool): proxy quarantine state machine

Ports xrouter's quarantine pattern: a proxy that keeps failing is parked for a
TTL instead of being dialed on every rotation step.

- Quarantine records per-proxy outcomes: 2 forbidden hits or 3 net-fail hits
  park it for 10 minutes; a TLS cert-verify failure parks it immediately for 30
  minutes; a success clears the counters.
- Filter drops quarantined proxies from a candidate list.
- In-memory and process-local, mirroring the resilience circuit breaker.
- Tested with a fake clock (threshold, TTL expiry, success reset, cert-verify,
  filter), so no real waiting.

Call-site wiring (pool test results feeding RecordResult) follows in the
dashboard handler.
