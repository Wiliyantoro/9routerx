## Fixed
- Report a server error on stderr instead of through `log.Fatal` after `LOG_FILE` has been closed, so the failure message is never lost.

## Verification
- `go test ./cmd/9routerx/... -count=1`
- Full CI on the pull request.
