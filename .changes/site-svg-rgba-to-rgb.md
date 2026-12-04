## Fixed
The five `docs/diagrams/*.svg` colored their fills, strokes and SMIL `stroke`
animation values with `rgba(r,g,b,a)`. GitHub renders these SVGs through a
sanitizer/librsvg whose handling of `rgba()` inside presentation attributes is
inconsistent — unsupported values fall back to transparent/black, so dark text
and cards vanished against the `#0e0f11` background and the hero read as "broken
colors".

Convert every `rgba(r,g,b,a)` in a `fill=`/`stroke=` attribute to
`rgb(r,g,b)` + `fill-opacity`/`stroke-opacity`, and the same values inside SMIL
`<animate values=...>` to `rgb(...)`. Semantically identical, and supported by
every SVG renderer including GitHub's.

167 attribute conversions + 70 animation-value conversions.

## Verification
- SVG audit re-run clean: root `<title>`/`<desc>` present, no purple/indigo,
  no non-ASCII, no `rgba(` left anywhere in the five files.
- go build + go test ./tools/sitegen/... green.
