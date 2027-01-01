### Fixed

- The ACP client now owns its stdout/stderr pipe read ends, so `exec.Cmd.Wait` cannot close them before the readers consume the child's final stdout lines.
- Reader goroutines are tracked with a `sync.WaitGroup` over dedicated `os.Pipe` pairs.
- After the child exits, the drain is bounded: if a descendant keeps the write ends open, the client closes its read ends after a timeout instead of keeping `Done` open forever.
- Clean stdout EOF releases callers even when the child process keeps running. The read ends are closed after the readers finish once the child exits, or by `Close`.
- A buffered RPC response is preferred over `Done` when both are ready.

### Verification

- `gofmt -l internal/acp`
- `go test ./internal/acp -count=1`
