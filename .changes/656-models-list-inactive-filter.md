### Fixed

- `buildModelsList` (model lookup) passed a nil `usable` map while the all-rows-inactive branch of `buildModelsListForMode` narrows the catalog to the noAuth subset, so every static catalog and custom model was filtered against an empty map and only combos survived. It now passes the connected/noAuth provider set, matching the `/v1/models` listing path.

### Verification

- `go test ./internal/handlers/chat/ -run TestBuildModelsList_OnlyInactiveConnectionsKeepsNoAuthSubset -count=1` (fails before the fix with 0 models, passes after)
- `go test ./internal/handlers/chat/ -count=1`
