### Fixed

- A 429 no longer deactivates a provider connection. The existing account/model cooldown already parks it, and the selector retries it automatically once the cooldown expires, so an operator no longer has to re-enable the key by hand.

### Verification

- `go test ./internal/handlers/chat ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/chat ./internal/handlers/dashboard`
