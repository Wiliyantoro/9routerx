---
bump: patch
---

fix(tunnel,mitm): stop tunnel watcher leak + interruptible watchdog sleep + mitm timeout

Three small fixes from the re-audit:

- **tunnel**: `watchURLChange` (started after the quick-tunnel URL resolves)
  parked on `range urlCh` and never exited — one leaked goroutine per tunnel
  enable. `urlCh` is now closed when both pipe-scanner goroutines return, so
  the watcher exits when the cloudflared process dies.
- **tunnel watchdog**: `time.Sleep(networkSettle)` (2500 ms) inside the
  `network.C` branch held `Stop()` for the full settle window and swallowed
  `ctx` cancellation. Replaced with an interruptible `select` on
  `time.After / ctx.Done / w.stop`.
- **mitm**: `routerClient.Timeout` dropped from 5 minutes to 60 seconds. A
  slow upstream would otherwise hold one goroutine+socket for 5 minutes per
  request during a shutdown window.
