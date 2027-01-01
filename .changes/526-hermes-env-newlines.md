## Fixed

- `writeHermesEnv` now rejects an `apiKey` containing `\r` or `\n` before reading or writing the profile `.env`. Without this check, `upsertEnvVar` would emit the value verbatim and an embedded newline could inject additional environment variables (for example `TELEGRAM_BOT_TOKEN=...`).
- Rejection happens first, so no directory is created and the existing `.env` stays byte-for-byte unchanged.

## Verification

- `TestWriteHermesEnv_RejectsNewlines` — `\n`, `\r` and a newline-only value all return an error and leave the existing `.env` unchanged.
- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/media`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/media/...` — 0 issues
