### Fixed

- The dashboard connect endpoint now rejects an omitted, empty or whitespace-only `apiKey` with HTTP 400 `apiKey is required`, matching the CLI's required `--api-key` check, so an adapter can no longer overwrite a working client credential with an empty value.

### Verification

- `go test ./internal/handlers/dashboard -run 'TestHandleConnectClient' -v -count=1`
- `TestHandleConnectClientRejectsEmptyAPIKey` (omitted / empty / whitespace; asserts 400 and the config file is byte-identical)
- `go test ./internal/handlers/dashboard -count=1`
