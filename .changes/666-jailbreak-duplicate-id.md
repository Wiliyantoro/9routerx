### Fixed

- Duplicating a jailbreak preset onto an existing id now answers `409 Conflict` instead of silently replacing that preset. The automatic `<id>-copy` name probe also counts stored rows, so a rules-only preset with an empty prompt is no longer overwritten.

### Verification

- `go test ./internal/handlers/dashboard/ ./internal/db/ -count=1`
- `TestJailbreakDuplicateRejectsTakenID`
- `TestJailbreakDuplicateAndReorder`
