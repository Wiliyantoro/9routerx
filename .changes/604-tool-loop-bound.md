### Fixed

- The tool-loop watchdog session map stays within its 2048-entry cap even when every session is still fresh, by evicting the least recently seen session before inserting a new one.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/handlers/chat -run TestToolLoop -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/handlers/chat`

