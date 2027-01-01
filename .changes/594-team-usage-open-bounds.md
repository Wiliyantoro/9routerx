### Fixed

- Team usage reports now treat an empty `startISO`/`endISO` bound as unbounded. The MCP all-time report passed both empty and matched no rows; it now returns the team's full history.

### Verification

- `go test ./internal/db -run 'TestTeamUsageReportAggregation' -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
