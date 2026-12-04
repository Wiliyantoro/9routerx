## Added
- A circuit breaker opening now triggers an operator notification
  (`resilience.circuit-open` → webhooks/telegram fan-out), delivered only when a
  Telegram/webhook target is configured — opt-in off by default.
- The breaker state itself is unchanged: the open hook is a package var wired at
  boot (`resilience.SetOnOpen`), nil by default so the breaker's behavior is
  identical until a target exists. No new breaker logic.

Note: the read-only breaker panel was already exposed at `GET /api/resilience`
(dashboard) and the A2A skill; A6 only adds the OPEN notification.

## Verification
- `TestOnOpenHookFiresOnOpen` (hook fires exactly once on OPEN with the provider
  name) + `TestOnOpenNilHookSafe` (unwired hook never panics) green.
- go build, go vet, gofmt clean; internal/resilience + internal/app suites green.
