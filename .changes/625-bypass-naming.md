### Fixed

- The assistant-message `{` bypass now returns the naming response instead of the CLI clear-terminal text.

### Verification

- `go test ./internal/handlers/chat -count=1`
- `TestHandleBypassRequestAssistantBraceIsNaming`
