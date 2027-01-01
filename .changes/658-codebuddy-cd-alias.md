### Fixed

- Dashboard: a CodeBuddy connection saved under the `cd` alias is recognized again. `isCodebuddyFamily` now covers `cd` (mapped to `codebuddy-cn` in `providers/aliases.go`), so the models catalogue and the listability check no longer answer 400 `provider cd does not support models listing`.

### Verification

- `go test ./internal/handlers/dashboard/ -run 'TestWriteConnectionModels_NoModelsRouteProviders|TestCodebuddyFamilyRecognizesCDAlias' -count=1`
- `go test ./internal/handlers/dashboard/ -count=1`
