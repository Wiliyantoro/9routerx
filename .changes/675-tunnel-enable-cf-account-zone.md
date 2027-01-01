## Fixed
- Enabling the Cloudflare tunnel now persists `tunnelCfAccountId` and `tunnelCfZone` alongside the API token (only when provided, so omitted fields keep stored values). Repair no longer has to enumerate `/accounts` when the token lacks `Account:Read`.

## Verification
- `go test ./internal/handlers/dashboard -run 'TestTunnelEnable|TestTunnelRepairOrigin' -count=1`
- `go test ./internal/handlers/dashboard -count=1`
- `go test ./internal/tunnel -count=1`
- `go vet ./internal/handlers/dashboard/`
