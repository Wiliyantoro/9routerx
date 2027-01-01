## Fixed
- `opencode reset` no longer deletes a user-owned `agent.explorer` object. The
  whole-object delete now runs only when the explorer model is ours and the
  object holds no foreign keys; otherwise only our `model`, `description` and
  `mode` keys are removed.

## Verification
- `TestOpenCodeResetExplorerOwnership` covers a foreign explorer, an owned one
  with an extra user key, and an all-ours one.
