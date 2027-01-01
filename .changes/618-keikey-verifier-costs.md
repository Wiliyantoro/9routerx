### Fixed

- Argon2 verifiers with zero or overflowing memory, iterations or parallelism are rejected during decoding instead of panicking authentication or silently changing the work factor.

### Verification

- `go test ./internal/keikey/ -count=1`
- `TestDecodeVerifierRejectsOutOfRangeCost`
