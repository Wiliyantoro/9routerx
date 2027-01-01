## Fixed

- Saving auto-ping settings no longer deletes the stored schedules or connections the payload did not mention when the stored settings cannot be read: the read error now fails the write instead of merging against an empty configuration.

## Verification

- `go test ./internal/handlers/dashboard -run 'TestMergeAutoPingSchedulesReadErrorRefusesWrite|TestUpdateSettingsAutoPingReadErrorIsRefused' -count=1 -v`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
