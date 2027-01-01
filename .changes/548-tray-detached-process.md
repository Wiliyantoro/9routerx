### Fixed

- The tray companion now starts in its own detached session and writes stdout/stderr to `tray.log` in the daemon run directory instead of inheriting the launching terminal handles.
- `tray.log` is trimmed at open time when it exceeds the gateway log cap, and a non-regular file at that path is rejected so opening a FIFO cannot block startup.
- If the tray log cannot be opened, output falls back to the null device instead of preventing the tray from starting.

### Verification

- `gofmt -l cmd/9routerx internal/proc`
- `go test ./cmd/9routerx ./internal/proc -count=1`
