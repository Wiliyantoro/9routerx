## Added
- The providers page can select connections by status (`Active`, `Quota Exhausted (429)`, `Invalid API key or base URL`) in addition to Select All.

## Changed
- A provider API key that returns an account-scoped 429 is automatically disabled after a chat fallback or connection test until the operator re-enables it.
- Connection-test failures now persist the upstream `errorCode` and report a 429 as `Quota Exhausted (429)` instead of a generic invalid-key error.

## Verification
- `go test ./internal/handlers/chat ./internal/handlers/dashboard ./internal/providers ./internal/db -count=1`
- `bun test src scripts` (1049 pass)
- `bun run build`, `bunx oxlint --deny-warnings`, `bun run ratchet:svelte`
