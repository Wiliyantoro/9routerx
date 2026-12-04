## Added
- Cache-aligned tool ordering (A12). When the client's `tools` array is
  insertion-order-dependent, two logically identical requests can carry
  different byte prefixes and miss a provider's prompt cache. With the knob on,
  ONLY that array is stable-sorted by function name (tie-break: the tool's own
  raw bytes, so duplicate names still land deterministically). Messages, content
  blocks, system and `tool_choice` are conversation semantics and stay
  byte-untouched, as is each tool object's own formatting.
- Default OFF via `9ROUTERX_CACHE_ALIGN=1`; unset keeps the request body
  byte-identical to what arrived.
## Verification
- Red-first: the suite failed to build before `CacheAlignTools` existed.
- Sort fires for OpenAI (`function.name`) and Claude (top-level `name`) shapes;
  multiset of tools unchanged; two out-of-order-but-identical requests align
  byte-identical; duplicate-name tie-break deterministic; no-tools / empty /
  single / already-sorted are byte-identical no-ops; malformed body is a no-op;
  `tool_choice` and non-tools fields undisturbed; env gate defaults off.
- `go vet ./...` clean; full `go test ./... -count=1` green.
