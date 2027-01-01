### Fixed

- `sealConnectionData` keeps fresh nested `providerSpecificData` secrets instead of overwriting them with the value already sealed in the slot.

### Verification

- `go test ./internal/db -count=1`
- `TestVaultNestedRotationOverwritesSealedValue`
