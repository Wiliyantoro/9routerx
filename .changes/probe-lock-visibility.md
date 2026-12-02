## Fixed
- L-1a: A passing "Test model" probe now clears the model lock and account cooldown it just proved stale. Previously the probe's success path returned early BEFORE the unlock block, so a green badge cleared nothing — the dashboard showed the model healthy while every real request was still rejected on the locked account.
- L-1b: The verdict now surfaces lock state. `locked` + `lockedUntil` are set when another account serving the same model is still cooling; the SPA badge reads `OK (another account cooling until ...)`. A plain green badge without that signal hid a parked account.
- The probe fix does not regress #280 — probe writes are still gated and no usage row is recorded.

## Verification
- Red-first: `TestPingConnection_ClearsLocksOnSuccess` failed before the fix (probe left model locked and account cooling), then passed after the unlock block was extracted to `clearLocksOnSuccess` and called before the probe return.
- Red-first: `TestProbeModelForHealth_FlagsOtherParkedAccount` failed before the frontend fix (verdict did not set `locked`), then passed after `earliestModelLock` was added.
- Mutation proof: commenting out the `earliestModelLock` call made `TestProbeModelForHealth_FlagsOtherParkedAccount` fail again.
- Full local gates: `go vet ./...`, `go test ./... -count=1`, `bun test src` (928 pass), `bun run build`, `bun run lint` (0/0).
