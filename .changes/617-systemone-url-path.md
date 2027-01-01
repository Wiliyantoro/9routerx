### Fixed

- Building the systemone URL no longer panics when the configured path has no leading slash or trims to empty; the path is normalized and joined to the saved host.

### Verification

- `go test ./internal/handlers/media/ -count=1`
- `TestBuildSystemoneURL`
