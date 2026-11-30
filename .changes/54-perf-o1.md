### Added
- O-1: cached resolved DNS addresses in the safe transport (45s success TTL, 3s error TTL). The SSRF `ControlContext` guard still checks the resolved address on every dial; literals bypass the resolver.
- O-2: optional `9ROUTERX_GOMEMLIMIT` soft heap limit. Unset keeps the Go default; invalid values are logged and ignored. Documented in README and `wiki/operations.md`.
- O-3: Vite `manualChunks` splits the Svelte runtime and Tailwind packages into a separate `vendor` chunk.
- O-4: per-regime stall timeout resolver with a 120s free-tier budget; per-provider timeout and the global env override take precedence.

### Verification
- Each task ID was TDD-led: failing tests observed before implementation (`TestAddrCache*`, `TestParseMemoryLimit`, the manualChunks config test, `TestResolveStallTimeoutForRegime`), then green after the fix.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run build` and `bun run ratchet:svelte` green (0 new svelte errors, 63 baseline).
- Build output contains separate `vendor-*.js` and `index-*.js` chunks.
