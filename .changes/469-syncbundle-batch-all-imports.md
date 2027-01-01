## Changed

- Sync-bundle import and export batch their id lookups instead of issuing one
  SELECT per row: `importTeams` uses `GetTeamsByIDs`, `importAPIKeys` uses
  `APIKeyIDsExist`, `exportConnections` uses `GetProviderConnectionsByIDs`, and
  `exportAPIKeys` uses `BillingTeamIDsForKeys` for billing-team attribution.
- Batch id lists are issued in chunks of 500, so a large bundle stays under
  SQLite's bound-variable limit.
- The batch methods handle sealed (vault) columns exactly like the single-ID
  getters, so credential decryption is unchanged.

Default behaviour is unchanged — only the import/export path gets faster.

## Verification

- `go build ./...`
- `go test ./internal/db/ ./internal/syncbundle/`
