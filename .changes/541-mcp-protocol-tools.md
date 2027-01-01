## Fixed
- MCP server now returns the standard content/structuredContent/isError tool result, object inputSchema.properties, and accepts ping/notifications/initialized; list_models returns the real free-model catalog.

## Removed
- Pointer-stub MCP tools cache_stats, resilience_status, backup_create and quota_check (14 -> 10 tools, all real).

## Verification
- internal/mcpserver tests: content wrapper, ping/notification, object schema, isError vs unknown-tool RPC error; CI on PR #541.
