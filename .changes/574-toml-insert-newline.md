### Fixed

- Inserting a TOML key into a section whose last line has no trailing newline no longer glues the new key onto that line.

### Verification

- `go test ./internal/clientconfig -count=1` (Windows)
- CI on Linux
