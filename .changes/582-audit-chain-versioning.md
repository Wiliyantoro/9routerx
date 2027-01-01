### Fixed

- Audit chain entries now hash a length-prefixed canonical form that includes `beforeJSON` and `afterJSON`; legacy entries still verify, versions must move forward, and empty-hash rows inserted after the chain started are reported as a break.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/db -count=1` (Windows)
- CI on Linux
