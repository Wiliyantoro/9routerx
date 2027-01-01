### Fixed
- MiMo free lane: the 401/403 auth retry reused the same `*http.Request` whose body the first `Do` had already drained, so the retry sent an empty payload while `ContentLength` still advertised the original length. The body is now reset from `req.GetBody()` before the retry, and an unreplayable body is reported as an error instead of being sent empty.

### Verification
- `TestMimoFreeRetryReplaysRequestBody` (new): fake transport answers 401 on the first call and 200 on the retry; asserts both attempts carried the same non-empty payload. Fails on `origin/main` (`retry body = ""`), passes with the fix.
- `go test ./internal/handlers/chat -count=1` green.
