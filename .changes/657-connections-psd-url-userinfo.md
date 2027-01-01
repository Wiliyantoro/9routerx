## Fixed

- `sanitizeProviderConnection` in `internal/handlers/dashboard/connections.go` only ran `connectionProxyUrl` through `maskURLUserInfo`; every other URL-bearing `providerSpecificData` field (`baseUrl`, `azureEndpoint`, `resourceUrl`, `gheUrl`, ...) was copied verbatim, so embedded `user:password` could reach a read-scoped dashboard token. All whitelisted string fields are now masked, which also covers future URL fields.

## Verification

- `go test ./internal/handlers/dashboard -run 'TestSanitizeProviderConnection_(ProxyURLUserInfo|ProviderSpecificURLUserInfo)' -count=1`
- `go test ./internal/handlers/dashboard -count=1`
