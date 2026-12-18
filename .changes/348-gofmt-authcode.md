## Fixed
- gofmt spacing fix in internal/handlers/oauth/authcode.go (formatting only, no behavior change) — unblocks the lint new-findings gate for all open PRs.

## Verification
- `gofmt -l internal/handlers/oauth/authcode.go` clean; `go build ./internal/handlers/...` passes.
