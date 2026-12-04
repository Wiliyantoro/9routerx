## Added
- Guardrail chaining (A14). With the knob on, EVERY guardrail policy that
  matches a request across the scope chain (global -> provider -> model ->
  apikey) runs in order against the content, their findings are merged, and the
  strictest action wins (a `mask` from one and a `block` from another resolve to
  `block`). A masking guard threads its rewritten text into the next guard, so a
  later detector sees redacted content rather than the original secret.
- `Chain` exposes the same `Scan`/`ScanJSON`/`Enabled` surface as a single
  Engine, so the inbound tap holds either without knowing which.
- Default OFF via `9ROUTERX_GUARDRAIL_CHAIN=1`; unset keeps the historical
  single-guardrail behaviour (most-specific policy wins outright) — identical
  resolution, byte-identical enforcement.
## Verification
- Red-first: `TestResolveChain_*` / `TestChain*` failed to build before `Chain`
  existed.
- Gate off returns exactly one engine (last-wins, matching `Resolve`); gate on
  runs all matching policies (strictest wins); mask carries into the next guard
  (both PII and injection findings present); empty/malformed chain is inert or
  skips the bad row.
- Existing guardrail suite (engine, middleware, inbound taps) green unchanged.
- go vet clean; full `go test ./... -count=1` green.
