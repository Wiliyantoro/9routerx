## Fixed
- S1 (security, MEDIUM-HIGH): tightened the OAuth redirect_uri validation. validRedirectURI previously accepted any absolute http(s) URL, so an attacker-crafted ?redirect_uri= could point the authorization code at a foreign domain. It now only honors the host the dashboard is served on or a loopback address; foreign hosts fall back to the gateway's own callback, and javascript:/data: schemes are refused outright.
- S1: getAntigravityRedirectURI keeps its fixed loopback fallback. Deriving it from the request host would reintroduce the redirect via a spoofable Host header (the CI test TestGetAntigravityRedirectURI caught exactly this), so the fallback is a loopback constant and only an allowlisted ?redirect_uri= overrides it.
- S1 (documented hazard): all 25 OAuth routes sit OUTSIDE the RequireDashboardSessionAuth group (router.go:537, after the authed group closes at :528). Closing the redirect_uri gap is the primary fix; the auth-boundary decision on those routes is recorded for the owner.

## Verification
- Red-first: TestAntigravityAuthorize_RejectsForeignRedirectURI failed before the fix (attacker.example honored), passes after. TestAntigravityAuthorize_RejectsDangerousSchemes (javascript:/data:), TestAntigravityAuthorize_AcceptsOwnLoopback (legitimate loopback still accepted), TestAntigravityExchange_RejectsForeignRedirectURI all pass.
- Existing TestHandleAntigravityAuthorize (localhost:20130 loopback) unchanged and green.
- Local gates: go build ./..., go vet ./..., go test ./internal/handlers/oauth/ + ./internal/handlers/chat/, bun test src (928 pass), bun run lint (0/0).
