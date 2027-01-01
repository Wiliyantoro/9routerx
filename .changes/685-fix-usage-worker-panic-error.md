### Fixed
- A panicking usage fetch worker now delivers an error instead of the zero reply, so Command Code and Grok CLI usage requests report the failure instead of `API error (0)` or `invalid JSON`.

### Verification
- `go test ./internal/handlers/dashboard -run 'TestRunUsageFetch' -count=1`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
