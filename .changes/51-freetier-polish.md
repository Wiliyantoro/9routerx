### Changed
- Reorganized the `/free-tier` catalog table into four sections by reset regime (daily, monthly, one-off credit, keyless) with a per-section row count, so recurring capacity reads before one-off credits.
- Combined the Models and Regime columns into one chip column, added a small live-status dot per provider (green healthy, amber low, red exhausted, grey no live data), and clamped long notes to two lines with the full text in a `title` tooltip.
- Gave the headline card a subtle gradient accent using existing design tokens; no new UI dependency or hardcoded color.

### Verification
- Added Indonesian and Chinese translations for the four regime labels and the new section heading; no English-only strings.
- `bun test src scripts` 938 pass; `bun run ratchet:svelte` 0 new errors (63 baseline); `bun run build` green.
- Visual screenshots at 375/768/1280 px are not included: this environment has no browser session against the running dashboard, so the responsive claim is limited to the Tailwind breakpoint classes and the existing table guards.
