### Fixed

- Smart combo load no longer discards rule-only edits: a changed rule list that adds or removes no model (a narrowed pattern selecting the same members, a deleted rule whose models are already gone) is persisted instead of answering `changed: false`. The endpoint also reads the stored `matchRules` column through `GetComboRules` and saves the refreshed rule snapshots from `smart.Reconcile`.

### Verification

- `go test ./internal/handlers/dashboard/ -count=1`
- `go test -tags integration ./internal/integration/ -run 'TestSmart' -count=1`
- `env -u GOEXPERIMENT golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/...` → 0 issues
