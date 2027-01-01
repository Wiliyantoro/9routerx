### Fixed
- Browser login on Linux no longer ignores the virtual display when the environment contains an empty `DISPLAY=`: the empty entry is dropped and the Xvfb `DISPLAY` is exported.

### Verification
- `go test ./internal/browserlogin` locally on Windows; CI covers Linux.
