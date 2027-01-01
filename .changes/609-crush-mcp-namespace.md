### Fixed

- Crush MCP entries written by the client-config adapter are now stored under `mcp.9router-<name>` instead of `mcp.<name>`. This stops the library definition from overwriting or deleting the operator's own MCP server when connecting or resetting.

### Verification

- `go test ./internal/clientconfig/ -count=1`
- `go test ./internal/clientconfig/ -run 'TestCrush|TestMCPServers' -count=1`
