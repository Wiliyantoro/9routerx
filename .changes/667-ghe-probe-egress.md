### Fixed

- GHE model-catalogue fetch (`internal/handlers/dashboard/ghe_copilot.go`) no longer ignores `probeHTTPClient`'s error. A bound proxy pool with no usable URL now aborts with `502` instead of falling back to `ghecopilot`'s direct-egress default client, which could send the stored Copilot credential from the host's own IP. An injected probe client still wins, and the handler never calls `ghecopilot.Client(nil)`.

### Verification

- `go test ./internal/handlers/dashboard/ -run 'TestGHE' -count=1` (new `TestGHEModelCatalogRefusesBoundPoolWithoutUsableURL` fails pre-fix by dialing the upstream, passes post-fix)
- `go test ./internal/handlers/dashboard/ -count=1`
- `go vet ./internal/handlers/dashboard/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/dashboard/`
