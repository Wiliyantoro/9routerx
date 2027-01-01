### Fixed

- `--color-text` was referenced by `web/src/index.css` and `ProviderTopologyCard.svelte` but never declared, so inactive topology labels fell back to `#e2e8f0` on the light theme at roughly 1.2:1 contrast. Both now use the declared `--color-text-main` token.
- Added a regression test that scans `index.css` and every Svelte component and fails when a referenced `var(--color-*)` token is not declared.

### Verification

- `cd web && bun test src scripts` (1051 pass)
- `cd web && bun run build`
- `cd web && bunx oxlint --deny-warnings`
- `cd web && bun run ratchet:svelte`
