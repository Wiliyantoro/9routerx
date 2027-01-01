### Fixed

- `HandleDevicePoll` no longer sends the internal connection-save error to the client. It logs the error with the provider on the server and returns a generic `Failed to save OAuth connection` with HTTP 500, so database or upsert details cannot leak through the OAuth response.

### Verification

- `TestHandleDevicePoll_SaveFailureDoesNotLeakDetail` — a closed database makes the save fail; the response is 500 with the generic message and contains no `sql:`, `database`, upsert or provider-save text. The detailed error is still logged.
- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/oauth`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/oauth/...` — 0 issues
