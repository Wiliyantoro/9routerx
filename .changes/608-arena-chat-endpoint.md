### Fixed

- The arena chat endpoint no longer appends `/v1/chat/completions` to provider registry URLs that already end in `/chat/completions`, and trims trailing slashes before deriving the path.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/handlers/dashboard -run TestArenaChatEndpoint -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/handlers/dashboard`

