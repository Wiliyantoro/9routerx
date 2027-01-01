### Fixed

- Every audit write now goes through the hash chain, and the previous-hash lookup skips legacy unchained rows, so a plain `InsertAuditLog` can no longer fork the chain and fail verification.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/db -count=1` (Windows)
- CI on Linux
