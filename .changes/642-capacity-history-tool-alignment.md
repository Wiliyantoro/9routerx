### Fixed

- History trimming no longer leaves an orphaned tool result at the start of the kept context, and no longer drops every user turn when the conversation ends on an assistant message.

### Verification

- `go test ./internal/handlers/chat -count=1`
- `TestStripHistoryForContextAlignsCutToUserTurn`
- `TestStripHistoryForContextKeepsLastUserWhenTailEmpty`
