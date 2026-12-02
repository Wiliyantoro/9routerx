## Fixed
- `internal/handlers/chat/fallback.go`: the request trace used a bare type
  assertion `fwdErr.(*upstreamError)`, which misses a wrapped error and records
  the generic "error" instead of the provider's HTTP status. Extracted into
  `chatTraceStatus` using `errors.As`, so a wrapped `*upstreamError` now
  surfaces the real status on `/debug/traces`.
- `internal/mcpserver/mcpserver.go`: the stdio stop check used `err !=
  context.Canceled`, which misses a wrapped `context.Canceled` and logs a
  spurious warning. Extracted into `isStdioCleanStop` using `errors.Is`, and
  treats nil (clean EOF) as a clean stop.

## Verification
- `TestChatTraceStatus_WrappedUpstreamError` / `_DirectUpstreamError` /
  `_ZeroStatusFallsThrough` prove wrapped and unwrapped upstream errors surface
  the provider status, and a zero-status error falls back to the generic token.
- `TestIsStdioCleanStop_WrappedCanceled` proves a wrapped `context.Canceled` is
  treated as a clean stop; `_` variant covers nil / direct / real failure.
- `go build ./...`, `go vet`, full `internal/handlers/chat` (114s) and
  `internal/mcpserver` suites pass.
