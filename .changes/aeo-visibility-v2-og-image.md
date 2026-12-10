---
bump: patch
---

feat(aeo): point og:image at the 1280x640 social preview

og:image was the square brand logo, 1.97 MB, which card renderers crop to a
strip and every crawler has to fetch in full for a thumbnail. The landscape
preview built earlier (docs/social/preview-1280x640.png) was never deployed and
never referenced.

The PNG is now losslessly re-optimized (377 KB → 170 KB), copied into the site
output by sitegen alongside the icons, and ogImageURL points at it. The logo
stays the favicon.
