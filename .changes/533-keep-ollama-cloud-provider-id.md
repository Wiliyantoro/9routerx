## Fixed
- The boot migration no longer rewrites stored `ollama-cloud` connections to
  `ollama`. `ollama-cloud` is a live provider id with its own registry entry,
  executor and model catalog, so the rewrite silently changed a connection's
  models and quota on every boot.

## Verification
- `TestMigrateLegacyProviderIDs` asserts a live `ollama-cloud` row is untouched
  and still covers the `muse-web` -> `yiyan-web` rename.
