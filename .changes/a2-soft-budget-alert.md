## Fixed
The daily-cost and request-limit soft-budget warnings used a hard-coded 90%
spend ratio, ignoring the per-key/per-plan `AlertPct` that the token-quota
warning already honoured. A key/operator setting an `AlertPct` of e.g. 50 got a
soft warning only at 90% spend for cost/requests while the token axis warned at
50%.

Both the daily-cost and request-limit warnings now read `AlertPct`
(`dailyCostWarnAt`), falling back to the historical 90% when unset — so an
unconfigured key behaves exactly as before.

## Verification
- Red-first: `TestDailyCostWarningHonoursAlertPct` (AlertPct=50 warns at 60%
  spend) failed before the change, green after.
- Existing `TestScannerConditionTriggers` (default 90%) and
  `quota_pressure_triggers_notification` still green (fallback preserved).
- go vet, gofmt clean; internal/notifications suite green.
