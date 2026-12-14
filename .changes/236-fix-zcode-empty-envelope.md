## Fixed
- Classify the zcode empty success envelope (`{"code":0,"msg":"","logid":…}` with no completion body, JSON and stream lanes alike) as a retryable 502 with a message naming the condition, instead of surfacing it as a generic "first choice carries no content" model fault. Envelopes that also carry `messages` or `content`, and bodies without a `code` member, pass through untouched.
- Scope the empty-envelope 502's cooldown to the attempted model in the chat failover loop (`IsZcodeEmptyEnvelopeError`), instead of the account-wide rate-limit lock. An account cooldown here would park unrelated models, and a connection replaced in place while a stream attempt is outstanding would inherit the old credential's lock through the shared connection ID.

## Verification
- `TestZcodeEnvelopeError_emptySuccessEnvelopeIsARetryableFault` — two empty-envelope shapes report 502 with the named message.
- `TestZcodeEnvelopeError_envelopeWithCompletionPassesThrough` and `TestZcodeEnvelopeError_codelessBodyIsNotAnEnvelope` — pass-through preserved.
- `TestIsZcodeEmptyEnvelopeError_scopesOnlyTheEmptyEnvelope` — only the classified empty envelope is model-scoped; the generic empty-response 502 and other faults stay account-scoped.
- `TestApplyBudgetDowngradeReroutesToCheapest` now also asserts the returned routing model and that the rewritten body carries it.
- `go test ./internal/proxy/...`, `go test ./internal/handlers/chat/` and `go build ./...` clean.
