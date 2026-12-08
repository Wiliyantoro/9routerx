---
bump: patch
---

fix(web): stop OAuth poll timers when ProviderDetailView unmounts

`devicePollTimer` and `codexPollTimer` were only cleared by
`closeOAuthModal` and a handful of endpoint handlers. Navigating away
mid-OAuth (back button, sidebar) destroyed the component without going
through that path, leaving a 1.5s `codexPollStatus` / device poll running
against an unmounted component's state indefinitely.

An `onDestroy` at component scope now calls `stopDevicePoll()` and
`stopCodexPoll()`, the safety net the endpoint handlers cannot provide.
