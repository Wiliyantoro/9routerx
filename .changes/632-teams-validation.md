### Fixed

- `SetApiKeyBillingTeam` rejects unknown or archived teams and unknown API keys without committing billing history.

### Verification

- `go test ./internal/db -count=1`
- `TestSetApiKeyBillingTeamValidatesTeamAndKey`
