### Added
- X-1: registered `freepi` (OAuth device flow + API key) with aliases `fp`/`free-pi`, 29 upstream models, base URL `https://api.freepi.ai/v1/chat/completions`, and web catalog artwork.
- X-2: `ForwardFreepi` executor with a per-token capacity-one FIFO queue, `x-client-version` header (env `FREEPI_CLI_VERSION`, 426 auto-lift with one retry), `max_tokens` clamp to 256 (env `FREEPI_MIN_MAX_TOKENS`, cap 4096), and bounded queue wait.
- X-3: OAuth device-flow helper with consent recorded before token poll (version "4", 6s timeout, 899s device-code lifetime).
- X-4: 24h conversation-to-account affinity pin.
- X-5: `/client-version` fixture test (min, default_model, models) from a manual 2026-11-30 probe.
- X-6: FreePI added to both free-tier catalogs (ad-supported credits, no invented monthly cap).
- X-7: guard tests `freepi_present` and `freepi_queue_limit_1` in `dispatch_lane_test.go` with mutation proof (removing the registry entry made the guard fail; restoring returned green).

### Not implemented (reported, not claimed)
- The 403 `ads_required` auto-handshake and the 200 pin-mismatch synthetic-403 path from the upstream executor are not ported. They need a live FreePI account to verify and are owner-gated.
- The device-flow backend helper is not wired into the AddConnectionModal UI; no live account was available for an end-to-end validation.
- Per the live 2026-11-30 `/client-version` probe, three models are flagged free (the brief listed four); the test asserts live evidence.

### Verification
- Each new behavior was TDD-led: failing test observed before implementation, green after. Queue serialization, clamp, device-flow ordering, affinity and models fixture all pass.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run ratchet:svelte` green (0 new errors, 63 baseline).
- No credential value appears in code, tests or fixtures.
