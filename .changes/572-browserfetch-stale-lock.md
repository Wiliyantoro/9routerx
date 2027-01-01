### Fixed

- Browser provisioning now reclaims a `.lock` left behind by a crashed installer, and the waiter deadline derives from the configured download timeout instead of a hardcoded 15 minutes.

### Verification

- `go test ./internal/browserfetch -count=1` (Windows)
- CI on Linux
