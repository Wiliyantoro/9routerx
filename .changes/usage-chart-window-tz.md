# Usage chart window filter aligned to its UTC day buckets

## Fixed
`buildDailyChartBuckets` (internal/handlers/usage_chart.go) keyed its buckets by
UTC calendar day (dayKeyFor = t.UTC().Format), but derived the history-scan
cutoff with `now.AddDate(...)` — which keeps `now`'s clock time. Those two
calendars disagree under a non-UTC zone: in a +07 zone at 04:43 local the bucket
keys are the UTC day (Dec 2) while the cutoff is anchored to the local day. The
oldest bucket's day therefore flipped in or out of the scan depending on the
hour and the runner's timezone, which made `TestUsageChartSingleScanPerCacheEntry`
's "29 seeded days inside the window" count wobble (4200 vs 4350) across zones
and time of day — the flake that red the CI race job after the v1.5.74 merge.

The scan cutoff is now anchored to UTC midnight of the oldest bucket's day, so
the range filter and the bucket keys speak the same calendar.

## Test
- `TestUsageChartSingleScanPerCacheEntry` seeds each history row at noon UTC of
  the UTC day i days before now's UTC day, so the boundary seed is always safely
  inside the window regardless of hour or zone (verified green across UTC,
  Pacific/Kiritimati +14, Pacific/Tongatapu +13, Asia/Jakarta +07,
  America/Los_Angeles -08, Pacific/Midway -11).

## Verification
- `go build ./...`, `go vet ./internal/handlers/`, and the full
  `internal/handlers` suite pass.
- All `TestUsageChart*` tests pass across six timezones spanning UTC-11 to UTC+14.
