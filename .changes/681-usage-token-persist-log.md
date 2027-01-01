### Fixed
- A failed write of rotated usage credentials is now logged with the connection id and provider instead of being swallowed. The row could keep a refresh token the provider had already invalidated, logging the account out on the next refresh with no breadcrumb.

### Verification
- `go test ./internal/handlers/dashboard -run TestPersistUsageTokens_LogsWhenTheRowCannotBeWritten -count=1`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...` (0 issues)
