## Fixed
- Stop the API key usage flush ticker at the beginning of server shutdown, make an in-flight flush cancellable so shutdown is not blocked, and write each delta in a transaction so cancellation cannot replay a committed increment. Unwritten deltas stay pending for the final drain.

## Verification
- `gofmt -l internal/app internal/db`, `go vet ./internal/app ./internal/db`, `go test ./internal/app ./internal/db -count=1`, including `TestStartApiKeyUsageFlushStopsOnStop`, `TestStartApiKeyUsageFlushStopWaitsForInFlightFlush`, and `TestFlushApiKeyUsageContextPreservesPendingOnCancel`.
