### Fixed

- A persisted `jwt-secret` file holding the `.env.example` placeholder, an empty value or fewer than 128 bits is now refused instead of being used as the HS256 signing key.
- `loadJWTSecret` now fails closed on read errors other than a missing file instead of trying to generate and publish a new key.

### Verification

- `go test ./internal/config -count=1` (Windows)
- CI on Linux
