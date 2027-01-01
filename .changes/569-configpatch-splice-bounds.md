### Fixed

- `splice` rejects an out-of-range span instead of panicking. Callers turn the rejected result into `ErrInternalInconsistency` through their existing read-back checks; dotenv reports the invalid span directly.

### Verification

- `go test ./internal/clientconfig -count=1` (Windows)
- CI on Linux
