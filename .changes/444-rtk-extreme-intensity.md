## Changed

- Headroom: `MinShrinkRatioForIntensity()` maps intensity to the
  phantom-savings shrink ratio (`minimal` 0.02 / `standard` 0.05 /
  `aggressive` 0.10 / `extreme` 0.20). In `extreme` mode any request
  carrying tool results is skipped entirely (text-only conversations only).
- Text RTK: `resolveLimits()` gains `extreme` — maxLines/maxChars ÷ 4
  (vs ÷ 2 for `aggressive`).
- Wiring: `RTKIntensity` already reached text compression through
  `RTKConfig()`, but Headroom always dispatched at `standard`. `fallback.go`
  now passes the intensity into `headroom.Compress(...)` from one
  request-scoped settings snapshot.

Default intensity remains `standard`, so behaviour is unchanged unless an
operator changes the persisted `rtkIntensity` setting (the `RTK_INTENSITY` env
var has no config binding — intensity is read from `SettingsData.RTKIntensity`
at startup). Existing `minimal` and `aggressive` settings now also change
Headroom acceptance, not just `extreme`.

## Verification
- `go build ./internal/... ./cmd/...`
- `go test ./internal/headroom/ ./internal/tokensaver/ ./internal/handlers/shared/` — all pass
