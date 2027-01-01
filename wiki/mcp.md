---
title: MCP Server
order: 10
section: Using the Gateway
---
# MCP Server
9RouterX ships a built-in Model Context Protocol server (`internal/mcpserver`).
It speaks JSON-RPC 2.0 over two transports: **stdio** (line-delimited requests,
for local IDE processes) and **HTTP POST** at `http://localhost:20128/api/mcp`.

## Enable it
The server is off until `ROUTERX_MCP_TOKEN` is set to a non-empty value. An
empty token means every call is refused: stdio exits with `mcp:
ROUTERX_MCP_TOKEN is not set; server disabled`, and the HTTP route answers 403.

| Deployment | How to set the token |
| :--- | :--- |
| systemd | `Environment=ROUTERX_MCP_TOKEN=<your-token>` in the service unit, then `systemctl daemon-reload && systemctl restart 9routerx` |
| Docker | `-e ROUTERX_MCP_TOKEN=<your-token>` on `docker run`, or the `environment:` block in compose |
| Tray / desktop | set the variable in the launcher environment before starting 9RouterX |

Do not put the token in a committed file. Rotate it by generating a new value
and restarting the gateway; existing clients must be updated to match.

## Authenticate
HTTP requests carry the token as `Authorization: Bearer <token>` or in the
`X-MCP-Token` header. Both must match `ROUTERX_MCP_TOKEN` exactly. The listener
is loopback by default: do not expose `/api/mcp` to a public network. Scope the
token to the operator who needs agent access and treat it like a dashboard
password.

## Tools
The server exposes 10 tools. Descriptions below come from `toolDefinitions()`
in `internal/mcpserver/mcpserver.go`; a tool returns a result object or a
tool-level error, never a JSON-RPC protocol error for business failures.

| Tool | Description |
| :--- | :--- |
| `list_keys` | List API keys with metadata (no raw secrets) |
| `get_health` | Gateway health and version |
| `list_models` | Free-model catalog entries per provider |
| `list_combos` | Combo configurations with strategies |
| `usage_summary` | Model latency row count; full usage via dashboard |
| `security_log` | Recent security events (last N, filter by severity); optional `limit` (default 50) |
| `notifications` | Notification feed with unread count |
| `team_usage` | Usage report for one team; requires `team_id` |
| `list_providers` | Provider connections with status |
| `get_settings` | Current gateway settings |

`list_models` returns the built-in free-model catalog (total, per-provider
counts, and provider/model/regime entries). `usage_summary` reports the model
latency row count only; the full usage breakdown lives in the dashboard.

## Client configuration
Generic `mcpServers` block for Claude Code, Cursor or another MCP client
(HTTP transport):

```json
{
  "mcpServers": {
    "9routerx": {
      "url": "http://localhost:20128/api/mcp",
      "headers": { "Authorization": "Bearer <ROUTERX_MCP_TOKEN>" }
    }
  }
}
```

For stdio transport, run the dedicated subcommand — it serves MCP only and
does not start the HTTP gateway:

```json
{
  "mcpServers": {
    "9routerx": {
      "command": "npx",
      "args": ["-y", "9routerx", "mcp"],
      "env": { "ROUTERX_MCP_TOKEN": "<your-token>" }
    }
  }
}
```

## JSON-RPC examples
List tools (no server call to localhost needed to read this page):

```bash
curl -s http://localhost:20128/api/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <ROUTERX_MCP_TOKEN>' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

Call one tool:

```bash
curl -s http://localhost:20128/api/mcp \
  -H 'Content-Type: application/json' \
  -H 'X-MCP-Token: <ROUTERX_MCP_TOKEN>' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_health","arguments":{}}}'
```

A `tools/call` result uses the standard MCP shape: a `content` array with one
`{"type":"text","text":"<JSON-encoded tool result>"}` block, the result itself
as `structuredContent`, and `isError` (`true` for a tool-level failure, which
is returned as a result, not a JSON-RPC error; an unknown tool name is a
JSON-RPC invalid-request error).

The server accepts `initialize`, `ping`, `tools/list`, `tools/call` and the
`notifications/initialized` notification (no response; HTTP answers 202 with no
body); any other method returns a JSON-RPC `method not found` error.
