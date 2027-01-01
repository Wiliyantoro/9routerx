### Fixed

- Listing jailbreak model configs now returns preset query and row scan errors instead of silently dropping entries and deleting orphaned bindings from a partial read.

### Verification

- `go test ./internal/db -count=1`
- `TestListJailbreakModelConfigsReturnsPresetQueryError`
