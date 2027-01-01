### Fixed
- Codex reset-credit consume now refuses a malformed or oversized request body with 400 instead of redeeming the first available credit with an empty selection token.

### Verification
- `go test ./internal/handlers/dashboard -run TestCodexResetCredit -count=1`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...`
