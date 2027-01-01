### Fixed

- The provider circuit breaker now resets its failure streak when a request succeeds in `CLOSED` or `DEGRADED`, so a success followed by a failure no longer opens the breaker for every API key on that provider.
- A `DEGRADED` breaker now requires fresh consecutive successes before closing instead of closing on the first success after earlier `CLOSED` successes.
- Client cancellations no longer charge the provider breaker as transport failures (status 0), preventing a closed tab from opening the breaker for other accounts.
- A canceled half-open probe returns its probe slot immediately without recording success or failure or escalating the provider cooldown.
- A probe that gets a semaphore refusal, a model-scoped upstream error, an unreadable error body, or a neutral answer (401/429/400) also returns its slot instead of stranding the breaker in `HALF_OPEN`.
- Probe releases are bound to the `HALF_OPEN` cycle they were admitted in, so a late release cannot free a slot in a newer cycle.
- A `HALF_OPEN` breaker closes only on success from its admitted probe, not on a straggler request admitted before the breaker opened.
- A failure from a non-probe request no longer reopens a newer `HALF_OPEN` cycle, and a probe success that lands after an operator reset still clears the failure count.

### Verification

- `gofmt -l internal/resilience internal/handlers/chat`
- `go vet ./internal/resilience ./internal/handlers/chat`
- `go test ./internal/resilience ./internal/handlers/chat -count=1`
