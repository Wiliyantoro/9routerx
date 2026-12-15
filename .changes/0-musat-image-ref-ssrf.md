## Fixed
- `musatResolveImageRef` fetched client-supplied image ref URLs with
  `http.DefaultClient`, so a caller could point the gateway at loopback,
  private-network or cloud-metadata addresses and read the answer back through
  the image it returns (SSRF). The fetch now uses an `http.Client` on
  `proxy.NewSafeTransport()`, whose dialer refuses private/reserved targets
  after DNS resolution, with the same `ALLOW_PRIVATE_NETWORKING` /
  loopback-context carve-outs every other guarded fetch in the repo honors.

## Verification
- `TestMusatResolveImageRefRefusesPrivateTargets` serves a local `httptest`
  image: without the fix the loopback fetch succeeds (test fails), with it the
  default context is refused and `proxy.WithAllowLoopback` still works.
- `go test ./internal/proxy/executor/` passes; `go build ./...` is clean.
