### Fixed

- `HandleComboSmartLoad` planned the smart-combo update from the pre-transaction combo read, then its `ReconcileCombo` callback discarded the transaction-current models and stored rules. It now recomputes the plan with `smart.Reconcile` inside the transaction, returns the refreshed rule snapshots and applied delta, and no longer overwrites a concurrent operator edit.
- The same callback now also writes when only the rules changed: a concurrent edit that had already added the matched model left `smart.Reconcile` reporting no membership change, so the submitted rules and their refreshed `resolved` snapshots were silently dropped. It compares the encoded stored and reconciled rules and reports dirty when they differ, while membership diffs stay empty when membership itself did not change.

### Verification

- `go test ./internal/handlers/dashboard -run TestSmartLoadMergesConcurrentComboEdit -count=1 -v` (new regression test; fails on origin/main with `models = [kenari/deepseek-v4], want the concurrent edit preserved`)
- `go test ./internal/handlers/dashboard -run TestSmartLoadStoresRulesWhenConcurrentEditAddsModel -count=1 -v` (new regression test; fails without the rules comparison with `changed = false, want true: the rules were stored`)
- `go test ./internal/handlers/dashboard -count=1`
- `go test ./internal/combos/smart ./internal/db -count=1`
- `env -u GOEXPERIMENT golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...` (0 issues)
