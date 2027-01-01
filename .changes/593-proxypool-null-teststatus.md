### Fixed

- Updating a proxy pool whose `testStatus` is `NULL` no longer fails with `converting NULL to string is unsupported`; the lookup scans `COALESCE(testStatus, '')` like the read path already does.

### Verification

- `go test ./internal/db -run 'TestUpdateProxyPoolAcceptsNullTestStatus' -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
