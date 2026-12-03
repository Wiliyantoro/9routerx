## Fixed
- `imageSize` (tools/sitegen/wiki.go) now reads an SVG's intrinsic size from the
  root `width`/`height` attributes (falling back to `viewBox`), instead of only
  the binary headers of PNG/GIF/WebP. The five new `docs/diagrams/*.svg` assets
  therefore carry `width`/`height` on the rendered `<img>`, satisfying the Pages
  build gate "every local image carries width and height" (it failed with "63
  local images but 58 carry width and height" before this).

## Verification
- go test ./tools/sitegen/... green; gofmt clean.
- Local render: all 20 `docs/` images in readme.html carry width+height,
  including the SVG diagram (e.g. readme-hero.svg → width="1600" height="420").
