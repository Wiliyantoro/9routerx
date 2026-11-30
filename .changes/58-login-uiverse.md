### Added
- L-2: Telegram button (`https://t.me/aiclub_id`, brand #26A5E4 SVG) under the sign-in panel, visible in every panel state, with `Telegram — AICLUB` i18n in id/zh dictionaries.
- L-3: GitHub/Docs header pills use the uiverse `elijahgummer/bright-chicken-11` treatment (MIT attribution in a style comment), rebound to `--9x-*` tokens; shine-sweep and ring effects gated behind `@media (hover: hover)` and disabled under `prefers-reduced-motion`.
- L-4: `LoginView.test.ts` source guard for the Telegram link, uiverse classes, mobile caption, attribution, hover gate and i18n keys.

### Fixed
- L-1: the default-password hint rendered as `default password is123456`; added a literal space so the mask code chip is separated.

### Verification
- Visual audit before/after at 375px and 1280px, light and dark themes (`web/e2e/_audit-login/before-*.png`, `after-*.png`). DOM inspection: h1 width stable across scramble samples (no layout flash), pills within viewport at both widths, `overflowX = 0` in all four AFTER states, Telegram button visible at mobile 375px (box x=41 w=293 h=36).
- L-4 mutation proof: replacing the Telegram href made `ships the Telegram link` fail; restoring returned 6/6 green.
- `bun test src scripts` 945 pass; `bun run ratchet:svelte` 0 new errors (63 baseline); `bun run build` green; `go test ./tools/sitegen/...` green.
- Note: light theme is an operator class (`.light` on `<html>`), not OS `colorScheme`; audit toggled the class to capture light screenshots.
