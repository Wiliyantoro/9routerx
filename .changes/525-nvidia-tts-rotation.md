## Fixed

- NVIDIA TTS connection rotation no longer stops on an upstream error that is classified as fallback-worthy (`ShouldFallback`). The failed connection is still locked for the model, then the request rotates to the next active connection instead of returning the first account's error immediately.
- When all connections are exhausted, or a pinned connection fails, the final response goes through the same generic terminal-error mask as other failures, so upstream error text is not leaked to clients.

## Verification

- `TestForwardNvidiaTTS_RotatesOnFallbackError` — first upstream returns `503 service unavailable`; the request rotates to the second connection, returns its audio, and leaves the first connection model-locked.
- `TestForwardNvidiaTTS_TerminalFailureWritesError` — single failing connection still returns `502` with no upstream detail.
- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/media`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/media/...` — 0 issues
