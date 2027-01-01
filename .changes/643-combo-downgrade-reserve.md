### Fixed

- Downgraded combo requests now reserve the cheapest member's estimated cost while spend is still below the limit, so concurrent downgrades cannot all pass against the same remaining budget.

### Verification

- `go test ./internal/handlers/chat -count=1`
- `TestComboBudgetGateDowngradeReservesRestrictedSpend`
