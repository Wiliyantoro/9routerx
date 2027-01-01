### Fixed
- Prune-usage requests with an unreadable or malformed body are refused (400, or 413 when the body exceeds the size limit) instead of silently falling back to the configured retention window and pruning with it.

### Verification
- `TestHandlePruneUsageHistoryRejectsUnreadableBody` and `TestRequestedLedgerDays` in `internal/handlers/dashboard/usage_retention_test.go`.
