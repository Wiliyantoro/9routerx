## Added
- Auth refresh deferral (A7, default OFF via `9ROUTERX_REFRESH_DEFERRAL=1`).
  `RunRefreshDeferred` adds TryLock semantics to the per-connection refresh slot:
  gate OFF keeps the current blocking path byte-identical; gate ON tries the lock
  once, and a caller that loses the race (a refresh already in-flight) returns
  immediately with the token it ARRIVED with instead of waiting for the in-flight
  exchange. The winner completes the exchange and persists it, so the next
  request adopts the fresh token via the existing adoption path.

## Preserved
- iFlow/Kiro passthrough is untouched: a caller whose own credential is not the
  stored accessToken still keeps its own secret (that logic lives in
  refreshOAuthLocked, not the oauth slot).
- A caller that wins the lock runs the full exchange exactly as the blocking
  path does.
- IsExpired has a 60s grace, so a non-waiting caller carries a valid token, not
  a dead one; today a failed refresh is already non-fatal (caller continues with
  its arrival token + log.Warn).

## Verification
- 4-way `TestRunRefreshDeferred`: gate OFF blocking; gate ON TryLock won; gate
  ON with a refresh in-flight returns fast with the caller's arrival credential
  and runs zero exchanges. (The iFlow/Kiro passthrough is asserted at the
  gemini_handler level, where the stored-vs-arrival comparison lives.)
- go build + go vet + gofmt clean.
