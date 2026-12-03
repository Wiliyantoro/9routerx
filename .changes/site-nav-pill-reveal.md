## Changed
- The masthead is now a floating glass pill (inset top gap + side margin, full
  pill radius, border + shadow on the inner panel) instead of an edge-to-edge
  bar. Same glass/backdrop-blur token, so the theme is unchanged — only the
  execution reads as a floating control over the page.
- Sections (other than the hero) reveal on scroll via IntersectionObserver:
  transform + opacity only, one-shot, and skipped entirely under
  prefers-reduced-motion where the sections simply render.

## Verification
- go build + go vet + gofmt clean; full ./tools/sitegen/... suite green.
- Local render: masthead-inner present, hero intact, content unchanged, and the
  reveal class is applied at runtime (progressive enhancement — no JS renders
  the sections normally).
