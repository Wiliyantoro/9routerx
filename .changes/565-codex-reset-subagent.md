### Fixed
- Resetting the Codex client configuration no longer deletes the user's `agents.default_subagent_model`, a key 9Router never writes.

### Verification
- `go test ./internal/clientconfig` locally on Windows; CI covers Linux.
