### Fixed

- Adding an auxiliary role no longer glues the new block onto the last line when the `auxiliary:` section ends without a trailing newline.

### Verification

- `go test ./internal/handlers/media/ -count=1`
- `TestAuxRoles_UpsertAtEOFWithoutTrailingNewline`
