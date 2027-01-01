### Fixed

- The daemon pid file is now written to a temp file, fsynced and renamed into place, so a crash mid-write cannot leave a truncated file that looks stale while the daemon still runs.

### Verification

- `go test ./internal/daemon -count=1` (Windows)
- CI on Linux
