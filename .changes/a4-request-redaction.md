## Added
- Operator-configurable request redaction applied to the stored `requestDetail`
  payload before it is persisted. Set
  `9ROUTERX_REQUEST_REDACTION=bearer|api-key|email` to mask bearer tokens, api
  key values, or email addresses. Empty/unset keeps the payload complete (the
  historical default), so an unconfigured gateway is byte-identical to before.

## Verification
- Red-first: `TestRedactRequestDetail_*` (off keeps payload byte-identical;
  bearer/api-key/email each mask their value while leaving unrelated fields
  intact) + `TestRedactionPresetFromEnv` (empty→off, each preset, bogus→off)
  all failed to build before `RedactRequestDetail` existed, green after.
- go build, go vet, gofmt clean; internal/handlers/chat usage tests green.
