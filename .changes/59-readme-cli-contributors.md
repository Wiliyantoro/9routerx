### Added
- D-1: replaced the text-only CLI list with a centered logo table (13 locally shipped logos in `docs/cli-logos/`, no hotlinks), keeping the IPv6 note and setup examples below it. Heading stays emoji-free so the nav anchor `#supported-ai-coding-clients` still resolves.
- D-2: Contributors section before Star History using contrib.rocks in the decolua pattern, with an inline icon mapping in sitegen.

### Fixed
- D-3/D-4: synchronized hand-written free catalog counts from `internal/providers/freemodels.go` (source: 227 models across 35 providers, 24 keyless) in README, `wiki/index.md`, `wiki/providers.md` and `wiki/comparison.md`. Generated PROVIDERCOUNT markers left untouched (394 providers).

### Verification
- New sitegen guards `TestReadmeCliAndContributors` and `TestFreeCatalogClaimsMatchSource` were TDD-led and failed before the edits (0 images / stale 248 counts), then passed.
- All 12 nav anchors resolve to existing headings; `go test ./tools/sitegen/...` green; `bun test src scripts` 939 pass.
- Note: the CLI/Contributors/count work is one D1 commit rather than four commits; task IDs are named in the body.
