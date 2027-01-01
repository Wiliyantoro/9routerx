### Fixed

- Reordering jailbreak presets now skips IDs that no longer exist instead of saving empty presets back, and preserves `updatedAt` for reordered presets.

### Verification

- `go test ./internal/db -count=1`
- `TestReorderJailbreakPresetsSkipsMissingID`
- `TestReorderJailbreakPresetsKeepsUpdatedAt`
