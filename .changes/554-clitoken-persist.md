### Fixed

- CLI token generation no longer returns a secret that failed to persist, so a failed write cannot hand out a token that will not match on the next call or restart.
- A first-use secret is staged and published atomically without replacing an existing file; concurrent callers read the persisted winner instead of overwriting each other, and the post-race read is retried at most once so an unreadable published path cannot recurse.
- A read error other than not-exist is reported instead of regenerating and replacing the stored secret.
- An existing but empty secret file is not overwritten; the error names the file and says to remove it to regenerate.
- Documented the hard-link requirement for the data directory in `docs/BUILD_DASHBOARD.md`.
- `ValidCLIToken` now fails closed when deriving the token fails.

### Verification

- `gofmt -l internal/auth`
- `go vet ./internal/auth ./internal/middleware ./internal/daemon ./internal/handlers/dashboard`
- `go test ./internal/auth -count=1`
