### Fixed
- Refreshed the Nous model catalog to the live 2026-11-30 roster: `upstage/solar-mini4:free`, `stepfun/step-3.7-flash:free`, `tencent/hy4-flash:free`, `upstage/solar-mini-4-5`. Removed six models that now 404 upstream, which made Test Connection report a valid key as invalid (issue #36-style false negative).
- The Nous validation probe now uses the active free model `upstage/solar-mini4:free` instead of the retired `poolside/laguna-xs-2.1:free`.
- Declared capabilities for the two newly catalogued models from live `/v1/models` `top_provider` values: `tencent/hy4-flash:free` (1048576 context / 65536 output, vision) and `upstage/solar-mini-4-5` (524288 / 131072).

### Verification
- `TestNousCatalogAgainstLiveFixture` written first and observed red (six stale ids plus the old validation model absent from the live fixture), then green after the catalog and validation model were updated. The fixture is a manual probe of 410 models from 2026-11-30; the unit test never calls upstream.
- Existing Nous assertions in `aggregators_test.go`, `nous_test.go`, `connection_probe_test.go` and `validate_test.go` were updated to the exact live model ids/caps (no assertion weakened).
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass.
- Owner-gated live Test Connection with a real Nous key remains unverified; no credential was available. The probe-level evidence is that the old model 404s while the new one is present in the live catalogue.
