---
bump: patch
---

perf(translator,usagetracker): hoist hot-path regexes; read connection names before the lock

Two hot-path cleanups from the re-audit:

- `repairLiterals` (translator/json_guard.go) compiled six regexes on every
  outside-string segment of every completion payload. They are now package-level
  vars alongside `trailingCommaRe`/`singleQuoteRe`.
- `usagetracker.buildPayloadLocked` ran `repo.GetProviderConnections` (a SELECT
  plus a per-row sub-query) while holding `t.mu.RLock`. Writers
  (`TrackPendingRequested`, `PushRecent`) blocked on that SQL for the duration,
  and the broadcast timer fires on every request completion. The lookup moved to
  `connNameMap(repo)`, called before the read lock at both call sites.
