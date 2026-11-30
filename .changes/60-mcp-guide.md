### Added
- M-1: `wiki/mcp.md` documenting the built-in MCP server from `internal/mcpserver` source: stdio and HTTP POST `/api/mcp` transports, `ROUTERX_MCP_TOKEN` auth (empty token disables the server), bearer/`X-MCP-Token` headers, all 14 tools with descriptions from `toolDefinitions()`, client config and JSON-RPC `tools/list` / `tools/call` examples. Registered in `seo.go` page descriptions and `site/llms.txt`.
- M-2: compact MCP Server section in README Key Features linking to the guide.

### Verification
- `TestMcpGuide` was TDD-led: failed with missing `wiki/mcp.md`, then green after the guide and wiring. It parses the 14 tool names from the source dispatch table and requires each in the doc.
- Site generation run locally: `_site-check/mcp.html` produced with token contract and listed in `sitemap.xml`.
- `go test ./tools/sitegen/...` green.
