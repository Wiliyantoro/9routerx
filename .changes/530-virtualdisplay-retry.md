## Fixed
- The virtual display used by headed web-logins on a displayless Linux host is
  now restartable. A `sync.Once` that never reset meant that after
  `stopVirtualDisplay` the next request got an empty `DISPLAY` with no error,
  and one transient Xvfb start failure disabled the feature for the whole
  process. The start is retried, a stopped Xvfb process is reaped, and a
  cached display whose Xvfb exited on its own is detected and replaced instead
  of being handed to the browser as a dead `DISPLAY`, and a login's cleanup
  callback stops only the display it acquired, not a replacement started by
  another login.

## Verification
- `TestAcquireVirtualDisplayRestartsAfterStopAndError` covers start, stop,
  restart, a failing start and the retry after it.
- `TestAcquireVirtualDisplayRestartsAfterExit` covers an Xvfb process that
  exits while its display is cached.
- `TestStopVirtualDisplayForKeepsReplacement` covers a stale cleanup callback
  that must not stop a replacement display.
