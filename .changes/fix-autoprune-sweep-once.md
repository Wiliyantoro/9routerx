---
bump: patch
---

fix(chat): collapse autoprune sweep to one goroutine, stop it on shutdown

`NewChatHandler` spawned a process-lifetime autoprune ticker on every
construction site (router + jailbreak handler = up to 4 per process), using
`context.Background()` that never cancels on shutdown.

The sweep is now guarded by a `sync.Once` (first caller wins, later callers
no-op) and starts on `shutdown.Context()` so it stops with the process.
