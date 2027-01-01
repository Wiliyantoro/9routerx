### Fixed

- The prompt-cache analytics cache no longer holds its mutex while running SQL. Reads take an immutable snapshot, query outside the lock, and publish the advanced copy; a slower reader cannot overwrite a newer watermark. This stops one slow analytics query from serialising every prompt-cache window.

### Verification

- `go test ./internal/db -run TestPromptCache -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
