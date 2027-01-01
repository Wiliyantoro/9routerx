### Fixed

- `ReplaceProviderConnectionPayloadFromBundle` now seals the new payload, clears sealed slots absent from it and updates the row in one transaction. Previously a failed payload update left the cleared slots committed, losing the credential. A forced update failure now rolls the whole replace back.

### Verification

- `go test ./internal/db -run TestReplaceProviderConnectionPayloadFromBundleRollsBackClearedSlots -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
