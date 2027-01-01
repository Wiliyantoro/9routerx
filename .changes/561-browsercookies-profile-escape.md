### Fixed
- Browser profile hints can no longer escape the browser user-data directory: non-local profile segments are rejected and every discovered cookie database path must pass `confineCookiePath` before it is returned.

### Verification
- `go test ./internal/browsercookies` locally on Windows, including `TestFindCookieDBRefusesProfileHintsThatEscape`; CI covers Linux.
