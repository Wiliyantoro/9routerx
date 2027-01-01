### Fixed

- Smart combo rules now refresh the set of present members after a removal, so a later matching rule can re-add a model instead of recording it as removed and excluding it.

### Verification

- `go test ./internal/combos/smart -count=1` (Windows)
- CI on Linux
