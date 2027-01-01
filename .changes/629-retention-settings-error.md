### Fixed

- The retention pass is skipped when settings cannot be read, instead of falling back to default retention and pruning rows the operator asked to keep.

### Verification

- `go test ./internal/db -count=1`
- `TestRunRetentionPassSkipsWhenSettingsUnreadable`
