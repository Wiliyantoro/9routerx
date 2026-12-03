## Fixed
- Two comparison tables (Supported Providers, Architecture Comparison) carried
  the provider-count GEN markers INSIDE backticks, so GitHub rendered the raw
  `<!-- GEN:... -->` HTML comments as visible text inside a code span. The
  markers now sit outside the code span: the derived count renders and the markup
  stays hidden. The regenerator still finds all 15 markers.
- The Supported AI Coding Clients table had ragged rows (4/4/4/3/3/4/4/2 cells),
  leaving empty trailing cells. The 28 clients are rebalanced into 7 rows of 4,
  so no cell is empty.
- The footer Telegram / GitHub / Issues icons had no width/height, so the
  Telegram glyph could render oversized. The three `.ico` SVGs now carry explicit
  16x16 to match the navbar icons.

## Verification
- go build + go test ./tools/sitegen/... green; gofmt clean.
- Rendered readme.html: derived counts (394/317/245) render; no `GEN:` text is
  visible.
