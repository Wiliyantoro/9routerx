## Changed

- Delete Failed in Proxy Pools no longer disables or attempts to delete failed pools that a connection or provider strategy still pins: the delete guard answered 409 for them, so they stayed behind with no lasting explanation. It now deletes only the unbound failed pools and opens a dialog listing each kept pool with the connection/provider that holds it, so the operator knows what to unbind first.

## Verification

- `bun test src/components/proxypools/helpers.test.ts` (27 pass) and `bun test src scripts` (1034 pass / 0 fail)
- `bun run lint`, `bun run check:svelte` (0 errors, 39 warnings = baseline), `bun run ratchet:svelte` (39 warnings, baseline 39)
