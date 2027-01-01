### Fixed

- `ValidateJSONSchema` now rejects schemas with a missing or unsupported `type` at any level, `null` documents, and explicit `null` `properties`/`items` entries instead of accepting them and letting the detector match every value. Supported types are `object`, `array`, `string`, `number`, `boolean` and `null`.
- Runtime schema parsing stays lenient so a stored schema with an unsupported node still enforces its valid sibling constraints.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/guardrails -count=3`
- `GOEXPERIMENT=jsonv2 go vet ./internal/guardrails`
