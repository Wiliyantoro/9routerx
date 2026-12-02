## Removed
Dead functions/types with zero callers, zero string-literal references, and no
reflection/interface reach (verified per symbol before deleting):
- `validateJSONSchema` (internal/guardrails/json_schema.go) — duplicate of the
  live `schemaValidate`.
- `bypassResponse` (internal/handlers/chat/bypass.go) — its shape was never
  used; `handleBypassRequest` builds its own anonymous structs.
- `visionProviders`, `pdfProviders`, `modelHasCapability`
  (internal/handlers/chat/combo.go) — a hand-maintained provider list that
  drifted from the real capability source (`capabilityFlag`).
- `modelLockoutSkipped` (internal/handlers/chat/strategy_omniroute.go) — the
  callers sweep the db lock directly; only `modelLockoutRecord{Failure,Success}`
  stayed in use.
- `removeEnvVar` (internal/handlers/media/hermes_yaml.go).

## Verification
- `go build ./...`, `go vet` on the touched packages, and full
  `internal/handlers/chat` (115s), `internal/guardrails`,
  `internal/handlers/media` suites pass.
- Deletion is behavior-neutral: all seven were unexported and unreferenced, so
  no exported surface changed.
