### Fixed

- The dashboard now keeps one `agentmemory.Store` per handler instead of opening a new store per request, so the store mutex serializes concurrent distills and one run's memories are no longer lost to a concurrent read-modify-write.
- Waiting on that shared store is cancellable: a request whose client went away returns instead of blocking behind an active distill.

### Verification

- `gofmt -l internal/handlers/dashboard internal/agentmemory`
- `go vet ./internal/handlers/dashboard`
- `go test ./internal/handlers/dashboard -count=1`
