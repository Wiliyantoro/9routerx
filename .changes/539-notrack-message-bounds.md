## Fixed
- `notrackPayload` no longer panics on short tool-enabled conversations. The
  shorthand branches indexed `messages[0]` / `messages[1]` before checking
  `!useTools` and the slice length, so an empty, system-only or user-only
  message list with `tools` crashed the executor.

## Verification
- `TestNotrackPayloadShortMessagesWithTools`,
  `TestNotrackPayloadShortMessagesWithoutTools`
