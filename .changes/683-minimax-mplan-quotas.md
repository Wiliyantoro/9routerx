### Fixed
- MiniMax M Plan usage windows are now sent as dashboard quota rows instead of empty objects, so their remaining percentage and reset time reach the dashboard.

### Verification
- `TestMiniMaxCodePlanWindows_SerializeAsQuotaRows`; `go test ./internal/handlers/dashboard -count=1`; `go vet ./internal/handlers/dashboard/`.
