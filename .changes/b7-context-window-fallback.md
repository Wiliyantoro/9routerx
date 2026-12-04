## Added
- Context-window fallback (B7). When enabled, a combo reroutes to the first
  candidate whose context window fits the estimated request size (cheap chars/4
  estimate via the existing prompt-token estimator). A request that would
  overflow the leading candidate skips to the smallest window that fits — the
  cheapest sufficient model wins — and a request that already fits stays at the
  first (cheap) candidate.
- Default OFF via the dashboard `contextWindowFallbackEnabled` setting: unset =
  never reroute, the historical byte-identical combo order. A candidate whose
  catalog declares no window is skipped (cannot be judged); if nothing fits, the
  loop falls through to the normal exhaustion path rather than forcing an unfit
  candidate.
- Distinct from F3 learned caps, which clamp max_tokens rather than rerouting.
## Verification
- Red-first: `TestContextWindowFallback_*` failed to build before
  `contextWindowFallback` existed.
- Gate off = never reroute; overflow skips to fit; fits stays at first; no
  declared window cannot judge; none-fit is no reroute.
- `go vet ./...` clean; full `go test ./... -count=1` green.
