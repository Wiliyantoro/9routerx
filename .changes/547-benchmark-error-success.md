### Fixed

- Benchmark runs no longer count a 200 response with a semantic error payload as a successful request. Non-stream JSON error documents and SSE error events (including `event: error`) are now classified as semantic errors.
- `completeBody` checks SSE events with `proxy.ScanStreamEvents` before accepting terminal markers such as `[DONE]` or `message_stop`.

### Verification

- `gofmt -l benchmark`
- `go test ./benchmark -count=1`
