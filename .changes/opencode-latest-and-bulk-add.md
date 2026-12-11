---
bump: patch
---

fix(opencode): follow the newer port's headers and model, and unblock Bulk Add

- opencode: User-Agent aligned to `opencode/latest/2.5.1/cli` (the value the
  newer Go port sends) in the proxy fingerprint, the KnownProviders static
  headers and the validation probe; `muse-ember-1.1-free` added to the static
  catalogue with its per-model window (1048576 / 270000).
- Bulk API-key add: validation is advisory again. A network error, or a
  provider whose validation is unsupported, used to count the line as failed
  and skip the create entirely; the single-add path saves with testStatus
  'unknown' in the same situation. Only a failed create counts as failed now.
