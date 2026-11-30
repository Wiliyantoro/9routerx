### Fixed
- G-1: removed the stale "155 providers / 248 free models" claims from `seo.go` page descriptions, the `template.go` meta description / og:description / twitter:description and the JSON-LD schema; replaced with source-derived 394 providers / 227 free models. `site/llms.txt` synced with the same counts and the MCP guide link.
- G-1: readme.html canonical and og:url now point at `readme.html` instead of the homepage root; wiki templates already used per-slug canonicals.
- G-2: Telegram footer/nav links in the site templates now carry an inline SVG icon (no new asset or dependency).

### Verification
- `TestSeoClaimsAndCanonical` was TDD-led: failed before the edits on stale claims, hardcoded readme canonical and a non-per-slug wiki template; green after. It generates the site with fixtures, parses every JSON-LD block, checks canonical/og:url per page and confirms the sitemap includes the MCP guide.
- Mutation proof: reverting the canonical to the homepage root made the guard fail in both source and generated-output checks; restoring returned green.
- `go test ./tools/sitegen/...` green.
