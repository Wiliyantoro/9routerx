## Added
- Codex `/v1/responses` continuation recovery, default OFF via
  `9ROUTERX_RESPONSES_RECOVERY=1`. When enabled and the upstream rejects the
  prior-turn reasoning signature / encrypted_content, the corrupted reasoning
  item is dropped from the history and the request is retried exactly once.
- Scope: Codex /responses lane only. The opencode-zen lane keeps its existing
  unconditional request-side drop and is untouched.

## Verification
- Red-first: `TestForwardCodexRecoveryPolicy` 3-way contract — signature error +
  enabled retries once (upstream called exactly 2x), a non-signature error keeps
  the single-attempt path (no over-match), flag off is byte-identical single
  attempt; a failed retry surfaces its own error (never swallowed).
- `TestClassifySignatureError` / `TestStripCorruptedReasoning` unit tests.
- `TestResponsesRecoveryEnvName` pins the exact knob spelling: the canonical
  `9ROUTERX_` name enables and the typo'd `ROUTERX_` spelling must NOT. Added in
  the pre-bump cross-check audit, which caught the missing `9` prefix that had
  orphaned the feature from the documented config surface.
- go build + go vet + gofmt clean; full ./internal/proxy/executor suite green.
