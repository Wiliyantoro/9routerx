### Fixed

- `RecordConnectionOAuthFailure` now reads and updates the OAuth park inside one `BEGIN IMMEDIATE` transaction, so concurrent rejections or a concurrent clear cannot overwrite each other with a stale read.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/db -count=1` (Windows)
- CI on Linux
