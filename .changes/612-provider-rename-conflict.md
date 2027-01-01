### Fixed

- Renaming a provider node now rejects a new id that already has an entry in `providerStrategies` or `providerOverrides` with `ErrProviderNodeRenameConflict`, instead of deleting the old entry and silently discarding the mapping. The dashboard maps this error to HTTP 409 `PROVIDER_NODE_SETTINGS_CONFLICT`.

### Verification

- `go test ./internal/db/ -run TestRenameProviderNode -count=1`
- `go test ./internal/db/ -count=1`
