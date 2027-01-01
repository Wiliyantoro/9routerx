### Fixed

- Combo reads (`GetComboByName`, `GetComboById`, `GetCombos`) now resolve the budget-columns schema probe once per read and pass that result to both the SELECT projection and `scanCombo`. Previously each side probed independently, so a transient probe error could pair the legacy projection with the budgeted scan shape or vice versa. A test pins the projection/scan destination count for both schema shapes.

### Verification

- `go test ./internal/db -run TestComboColumnListMatchesScanShape -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
