### Fixed
- The shared Xvfb virtual display is reference-counted, so a login that finishes early no longer stops the display another login still uses.

### Verification
- `TestVirtualDisplayStopsAfterLastRelease` covers two acquisitions, a duplicate release, and the final release; `go test ./internal/browserlogin` passes.
