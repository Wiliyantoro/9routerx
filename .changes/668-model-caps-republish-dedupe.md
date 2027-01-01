### Fixed

- `SetCustomModelCaps` no longer invalidates the process-wide capability and token-limit caches when the block it is given is already registered. `GET /api/models/caps` republishes every custom row of a provider on each request, so a read-only GET used to reset both caches once per row and rewrite unchanged rows into the `customCaps` registry. Equality is semantic: `ThinkingCanDisable` and `ThinkingRange` compare by value, not pointer identity.
- `SetCustomModelThinkingFormat` likewise skips dropping the cached entry when the stored format is unchanged (or absent and being cleared).

### Verification

- `go test ./internal/providers/ -count=1`
- `go test ./internal/handlers/dashboard/ -count=1`
- `go test ./internal/handlers/chat/ -count=1`
- New `internal/providers/capabilities_republish_test.go` fails on the pre-fix code ("republishing an unchanged block reset the capability cache") and passes after the fix.
