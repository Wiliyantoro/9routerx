### Fixed
- Keyring cookie passwords are tried exactly as stored before a whitespace-trimmed fallback, so secrets containing leading or trailing whitespace still decrypt while older `secret-tool` output that ends in a newline keeps working.

### Verification
- `TestSecretToolLookupPreservesStoredSecret` and `TestCandidatePasswordsTriesExactKeyringSecretBeforeTrimmed` (build-tagged `!windows && !darwin`, run by CI on Linux); `gofmt`, `GOOS=linux go vet ./internal/browsercookies`, `GOOS=linux go test -c ./internal/browsercookies`.
