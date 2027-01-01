### Fixed

- Server listener creation now happens in the Fx `OnStart` hook, so bind failures are returned as startup errors instead of terminating the process with `log.Fatalf` from the serve goroutine. Errors raised by `Serve` after startup are logged and request a clean shutdown.

### Verification

- `go test ./internal/app/ -run TestListenServerReturnsBindError -count=1`
- `go test ./internal/app/ -count=1`
