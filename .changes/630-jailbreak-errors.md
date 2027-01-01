### Fixed

- `GetJailbreakPreset` now propagates database and JSON parse errors instead of silently returning the empty default preset.

### Verification

- `go test ./internal/db -count=1`
- `TestGetJailbreakDocReturnsCorruptValueError`
