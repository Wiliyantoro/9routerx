### Fixed
- Provider node edits now update the node's name and data before renaming its id, so a failed update no longer strands the node under the new id with the old blob while the old URL stops resolving.

### Verification
- `TestHandleUpdateProviderNode_UpdateFailureKeepsOriginalID` injects a SQLite trigger that fails only the data update, then asserts a 500, the node still retrievable under the original id with its old name, and nothing under the new id. Fails on the previous order, passes now.
- `go test ./internal/handlers/dashboard/ -count=1`
