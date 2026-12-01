## Fixed
- T-1: an enabled tunnel now resumes at boot. The port shipped the tunnel package, every route and a fully tested watchdog, but nothing outside the dashboard handlers ever called into `internal/tunnel`, so a tunnel died on every restart and the watchdog never ran. `internal/app` wires both into the lifecycle hook, gated on the persisted `tunnelEnabled` setting and carrying the stored connector/API tokens.
- T-2: the dashboard's `tunnelWatchdogEnabled` and `tailscaleWatchdogEnabled` switches are live instead of inert. The watchdog gates read the settings row on every tick, so a toggle takes effect without a restart. Both gates fail closed: an unreadable settings row supervises neither lane rather than mutating the operator's tailnet.

## Verification
- `TestStartTunnelResume_HonoursTheSetting` covers all three cases: restart with the tunnel enabled resumes it, restart with it disabled leaves it down, and the resumed tunnel carries the persisted token. `TestTunnelGates_ReadTheLiveSettingsRow` pins the two gates' independence and their live reads; `TestTunnelGates_FailClosed` pins the unreadable-settings case.
- Mutation proof: forcing the `tunnelEnabled` gate open made the disabled case fail with "resume ran while tunnelEnabled was false"; restoring the gate returned green.
- Local gates: `go build ./...`, `go vet ./...`, full `go test ./... -count=1`, `bun test src` (926 pass), `bun run build` all PASS.
