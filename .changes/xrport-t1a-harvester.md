---
bump: patch
---

feat(proxypool): background proxy harvester daemon (default off)

A new `internal/proxypool_daemon` package fetches public proxy feeds,
deduplicates, TCP-prechecks, HTTP-probes through the existing dual-target
approach, and appends survivors to a dedicated "harvested" pool.

- ParseFeedLine accepts ip:port, user:pass@ip:port and URL lines.
- Cycle is dependency-injected (fetcher/dialer/prober/sink) so it is tested
  offline: dead proxies skipped, cross-feed dupes collapsed, target cap honored,
  nil deps are a no-op.
- RepoPoolSink appends to the harvest pool, creating it on first use.
- Start is once-guarded and runs on shutdown.Context().
- Settings: proxyHarvestEnabled (default OFF), proxyHarvestTarget,
  proxyHarvestLoopMinutes. Wired from app server startup.

An auto-scan/auto-delete pass (T1a PR-2) follows separately.
