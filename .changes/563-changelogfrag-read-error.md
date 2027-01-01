### Fixed
- Changelog fragment merging now returns non-`ErrNotExist` read errors from `CHANGELOG.md` instead of treating them as a first release and overwriting the existing changelog; fragments are left in place on failure.

### Verification
- `go test ./internal/changelogfrag` locally on Windows; CI covers Linux.
