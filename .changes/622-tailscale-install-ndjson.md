### Fixed

- Tailscale install progress now emits newline-delimited JSON records and correctly escapes output inside the JSON string, so the dashboard receives valid NDJSON lines.

### Verification

- `go test ./internal/handlers/dashboard/ -run TestTailscaleInstall -count=1`
- `TestTailscaleInstallEmitsNewlineDelimitedJSON`
