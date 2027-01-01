### Fixed
- Provider usage responses no longer drop `extra` fields when they carry a message instead of quota rows. The Codex reset-credit count now reaches the dashboard on the empty-window path, so the reset-credit chooser shows the real available count instead of 0.

### Verification
- `go test ./internal/handlers/dashboard -run TestFetchCodexUsage -count=1` (the new `toResponse()` assertion fails without the fix)
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
