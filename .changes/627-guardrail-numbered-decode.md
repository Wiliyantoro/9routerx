### Fixed

- Guardrail body rewrites preserve integers beyond float64 precision by decoding with `fastjson.UnmarshalNumbered`.

### Verification

- `go test ./internal/guardrails -count=1`
- `TestInboundMaskPreservesLargeNumbers`
