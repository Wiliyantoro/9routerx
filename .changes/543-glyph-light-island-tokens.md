## Fixed
- Rebind the light app surface, topology FX, chart series, shadcn alias tokens (`--chart-*`, `--background`, `--muted-foreground`, `--sidebar*`, `--9x-field-line`, …) and every dynamic `@theme inline` `--color-*` alias inside `.glyph-light`, so a light island rendered inside `.dark` no longer keeps dark colours.
- Set the island's default text colour in `@layer base` instead of on the unlayered token rule, so explicit Tailwind `text-*` utilities still override it while unstyled text stays readable.

## Verification
- `bun test src/lib/glyphLightTokens.test.ts` — 6 tests; fails on the pre-fix CSS (4 pass / 2 fail: 46 dynamic `--color-*` aliases missing and unlayered `color` detected), passes after the fix. Covers every `.dark` block, compares island tokens with the light `:root` values, and checks the layered text-colour rule.
- `bun test src scripts` — 1050 pass, 0 fail.
- `bun run build`, `bunx oxlint --deny-warnings`, `bun run ratchet:svelte` — all exit 0.
- `go test ./web/...` — pass.
