## Changed
- The project page, README page and wiki now load Manrope and Geist Mono from
  site/fonts/ (self-hosted latin woff2) instead of the Google Fonts CDN. A
  preload on the display face keeps text visible during load; the CSS stacks
  still fall back to Inter/system faces.

## Verification
- No fonts.googleapis.com / fonts.gstatic.com reference remains in
  tools/sitegen/.
- Both woff2 verified as Web Open Font Format v2 (wOF2 magic), ~15KB each.
- go build + full ./tools/sitegen/... suite green; gofmt clean.
