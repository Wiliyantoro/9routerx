## Added
- Statusline status endpoint (B5): `GET /api/statusline` serves a compact JSON of
  today's usage — totals plus per-provider and per-model rows, each carrying
  requests / errors / promptTokens / completionTokens / cost — for statusline
  integrations such as Claude Code or OpenCode. It reads only today's
  usageHistory (local-midnight cutoff) and never touches a live provider, so it
  is cheap enough to poll every few seconds.
- Default OFF via the dashboard `statuslineEnabled` setting: an operator who
  never turned it on gets a 404, so the route is effectively absent. When on it
  sits inside the `RequireDashboardSessionAuth` group, so it is never publicly
  reachable — a same-host statusline authenticates with the local CLI token or
  session the dashboard already uses.
## Verification
- Red-first: `TestStatuslineEnabledServesJSONShape` returned 404 (route absent)
  before the handler existed; green after.
- `TestStatuslineDisabledByDefault` (setting off = 404, default OFF);
  `TestStatuslineEnabledServesJSONShape` (ON = JSON shape with
  totals/byProvider/byModel/generatedAt and the seeded request in totals);
  `TestStatuslineSettingRoundTrips` (fresh install false, opt-in true).
- Auth refusal is not re-tested here — the route mounts in the
  `RequireDashboardSessionAuth` group the middleware package already pins.
- Route registered in both tables (RegisterRoutes + SetupDashboardRoutes) so it
  cannot 404 in one place while green in the other.
- `go vet ./...` clean; full `go test ./... -count=1` green.
