### Fixed
- Known single-dash flags such as `-port`, `-profile`, `-pretty`, `-path`, and `-pid` are no longer rejected as `-p` password flags; `-pSECRET` and `-proxySECRET` still are.

### Verification
- `go test ./internal/clientconfig` locally on Windows; CI covers Linux.
