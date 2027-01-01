### Fixed

- `CreateProviderConnection` and `CreateProviderConnectionFull` now insert, seal and redact the connection in one transaction. Previously the INSERT committed first, so a sealing failure left the plaintext credential row behind. A forced seal failure now leaves no row.

### Verification

- `go test ./internal/db -run TestCreateProviderConnectionRollsBackWhenSealingFails -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
