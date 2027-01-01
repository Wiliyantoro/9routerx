### Fixed

- `daemon.Stop` re-verifies the pid claim before signalling and clears the pid file only while it still holds that claim, so a PID recycled or a replacement daemon claimed during the graceful window is neither signalled nor erased.

### Verification

- `go test ./internal/daemon -count=1` (Windows)
- CI on Linux
