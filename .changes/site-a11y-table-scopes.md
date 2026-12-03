## Fixed
- Re-audit of the whole GitHub Pages site (26 pages) + wiki found header cells in
  the wiki tables emitted with no `scope` attribute, so screen readers could not
  map data cells to their column header. `addTableScopes` (tools/sitegen/wiki.go)
  now stamps `scope="col"` on every header cell in the rendered tables (both the
  readme and wiki pipelines); idempotent, so a th that already carries a scope is
  left untouched.

## Not defects (verified)
- 193 external links without `rel`: none of them use `target="_blank"`, so there
  is no tabnabbing exposure. The one `target="_blank"` badge already carries
  `rel="noopener noreferrer"`.
- Wiki sidebar `<h2>`s precede the article `<h1>` in the DOM because the sidebar
  lives in an `<aside>` landmark — legitimate, not a heading-order defect.
- Contrast: every dark and light token pair clears WCAG AA (5.2–16.5), verified
  against the `--9x-*` palette rather than eyeballed.

## Verification
- go build, go vet, gofmt clean; full ./tools/sitegen/... suite green.
- Re-render: all 155 header cells carry `scope="col"`.
