### Fixed

- Updating a connection with an opaque (non-JSON-object) `data` string now persists that payload instead of re-encoding the previous data map and answering 200.

### Verification

- `go test ./internal/handlers/dashboard/ -run TestHandleUpdateConnection_KeepsOpaqueDataString -count=1`
- `go test ./internal/handlers/dashboard/ -count=1`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...`
