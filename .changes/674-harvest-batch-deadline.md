## Fixed
- Proxy pool harvesting applies `harvestProbeTimeout` per candidate instead of one deadline for the whole batch. A cancelled probe is no longer indistinguishable from a dead one, so live proxies are not pruned when a large batch or client disconnect cancels the probes.

## Verification
- `go test ./internal/handlers/dashboard -run 'TestProbeCandidatesAbortsOnCancelledContext|TestHarvestProxyPool' -count=1`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
