## Fixed
Issue #82: a provider that retires a model but answers HTTP 200 with a
well-formed completion (whose content is only the retirement notice) was relayed
as a successful turn — no combo fallback, quota/cost accounted for a response the
user cannot use.

`EmptyUpstreamError` now checks the top-level soft-retirement markers
(`retired`, `deprecated`, `discontinued`) on a 200 body and, when present and
not `false`, reports the response as a 502 `UpstreamFailure`. That is the same
retryable shape the fallback layer already acts on
(`providers.RetryableStatusCodes`), so combo routing moves to the next candidate
instead of sticking to the retired model.

## Verification
- `TestEmptyUpstreamError` table gained the issue #82 cases: OpenAI-shape
  `retired` envelope, Claude-shape `deprecated` envelope, and `discontinued` all
  fail (red before the fix), while `retired: null` and an unrelated
  `retirement_policy_url` key still pass (no false positive).
- `TestEmptyUpstreamError_LenientAboutProviderBodies` still passes: a 200
  carrying a genuine answer is never converted into the 502 that ends combo
  fallback. A plain prose answer that merely mentions retirement is deliberately
  not matched — only the machine-readable envelope is.
- `go build ./...`, `go vet`, full `internal/proxy` suite pass.
