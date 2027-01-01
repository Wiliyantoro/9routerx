### Fixed

- Removing the 9router MITM hosts block now leaves the file untouched when the start marker has no matching end marker, instead of deleting every following line.

### Verification

- `go test ./internal/mitm -count=1`
- `TestRemoveHostsBlockLeavesUnterminatedBlock`
- `TestRemoveHostsBlockDropsTerminatedBlock`
