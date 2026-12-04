## Added
- Tool-catalog compression (B3). When enabled, the `tools` array on a chat
  request is shrunk before dispatch: long descriptions, examples and schema
  prose are stripped so a large catalog stops costing a big token prefix on
  every turn. Every tool stays present and callable, and every constraint the
  model needs to emit a VALID tool call is preserved — name, type, enum,
  default, required, const, `$ref`.
- Default OFF via `9ROUTERX_TOOL_CATALOG_SHRINK=1`; unset keeps the request body
  byte-identical to what arrived. Wired in the chat request path right after the
  A12 cache-align hook, so the shrink applies before routing/caching/dispatch.
## Verification
- Red-first: `TestShrinkToolCatalog_*` failed to build before `ShrinkToolCatalog`
  existed.
- Gate off = byte-identical (marshal before/after equal); ON strips prose and
  reduces size while keeping all 55 tools; constraints (enum, default, required,
  const, `$ref`, type) survive; a body with no/empty tools is a no-op either way.
- `go vet ./...` clean; full `go test ./... -count=1` green.
