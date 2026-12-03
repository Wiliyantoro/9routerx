## Changed
- Replaced the five `docs/diagrams/*.svg` with the owner's delivered versions
  (richer copy and layout than the placeholders committed in the earlier
  attempt).
- Root `width`/`height` set to the intrinsic `1600` x `<section-height>` on each
  (420/430/300/330/360). The delivered files carry `width="100%"
  height="100%"`, which collapses to the browser's default 300x150 box when the
  SVG is drawn through an `<img>`; the numeric root keeps them at full width.

## Verification
- SVG audit on all five: root `<title>`/`<desc>` present, no purple/indigo
  token, no non-ASCII, no stale catalog numbers in the text (the lone `248` is a
  `y1` line coordinate, not a count).
- go build + go test ./tools/sitegen/... green.
- Local render: all five emit `<img src=docs/diagrams/...>` carrying
  `width="1600" height="<H>"` (no 300x150 collapse).
