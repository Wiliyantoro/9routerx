### Fixed

- `9routerx service take-over` now reports a half-migrated host when it installs the new autostart but cannot start or health-check the gateway: the error names the installed backend and entry, the already-disabled legacy autostart entries, and recovery commands instead of returning a bare failure.

### Verification

- `gofmt -l cmd/9routerx`
- `go vet ./cmd/9routerx`
- `go test ./cmd/9routerx -count=1`
