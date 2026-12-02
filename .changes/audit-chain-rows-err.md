# Audit and analytics reads now fail loudly on truncation

## Fixed
- `VerifyAuditChain` (internal/db/auditlog_chain.go) checks `rows.Err()` after the
  scan loop. A read that fails partway (cancelled context, dropped connection,
  locked page) previously ended the loop early and returned an "intact" verdict
  over only the rows seen — a truncated audit log reported as clean, defeating
  the tamper-evident chain.
- The two `BackfillCompressionAnalytics` scan loops (requestDetails and
  usageHistory passes) check `rows.Err()`. A partial read would silently skip
  compressed rows and undercount savings. Logged, not fatal: this is a
  best-effort startup migration and must not abort schema init.
- `HandleGetBurnRate` budget projection checks `rows.Err()` and returns a 500
  instead of under-reporting armed budgets from a partial read.
- `PersistentLRUStore.Hydrate` checks `rows.Err()`. A truncated hydrate used to
  report success while the cache was missing entries that exist on disk,
  causing silent misses.

## Verification
- Source-guard tests (`*_ChecksRowsErr`) deterministically assert each loop
  checks `rows.Err()`, failing if a future refactor drops the check.
- `go build ./...`, `go vet`, and the full `internal/db`,
  `internal/handlers/dashboard`, `internal/semanticcache` suites pass.
