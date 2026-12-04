## Added
- Agent/contributor quick-rules index at `docs/agents/`: `core-engineering.md`
  (default-OFF byte-identical, TDD red-first, per-PR gates, changelog
  discipline), `ship-protocol.md` (one PR per item, no bump between PRs,
  forbidden operations, commit convention), and `platform-hazards.md`
  (CRLF/gofmt hazard, web/dist embed race, Git-on-this-checkout traps, the
  fastjson seam). These are the rules that previously lived only in task files
  and AGENTS.md's prose, extracted so an agent reads them before the first edit.
- AGENTS.md now links the index up top so it is discoverable.
- Placed under `docs/agents/` (tracked) rather than `.agents/` because
  `.gitignore` deliberately excludes `/.agents/` as per-machine tooling, not
  project content. AGENTS.md stays the full reference.
## Verification
- All three files present and linked from AGENTS.md; relative links resolve.
- No emoji, no unusual non-ASCII, valid markdown tables/anchors.
- Docs-only: no runtime code touched, so `go build`/`go vet`/`go test` are
  unaffected (B4 is n/a docs by spec).
