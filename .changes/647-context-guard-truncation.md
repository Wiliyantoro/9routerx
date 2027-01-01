### Fixed

- Context-guard truncation now respects roles and turns: every leading system message is kept, the tail starts on a turn boundary (never on a `tool` reply, never right after an assistant `tool_calls` message), and the guard reports `skip` instead of a bogus `truncate` when nothing was actually dropped.

### Verification

- `go test ./internal/handlers/chat/ -count=1`
- `TestContextGuardTruncateKeepsToolTurnsWhole`
- `TestContextGuardTruncateKeepsAllLeadingSystemMessages`
- `TestContextGuardTruncateNothingToDropSkips`
