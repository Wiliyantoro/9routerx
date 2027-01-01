## Fixed
- Vault rotation installs the new master key before re-wrapping stored DEKs.
  The old order wrote rows under the new key while the vault still held only
  the old one, so an error or crash mid-pass left those rows unreadable. The
  previous key stays in the retired slot, so partial states stay readable.
- Browser-session envelopes (`webexecSessions`) are migrated with the
  connection slots. Previously a second rotation could retire the key those
  sessions still needed.
- A distinct rotation is refused while a previous key is still loaded. That
  prevents dropping a key that remaining rows may need; a complete rewrap
  retires the previous key, so the next rotation is allowed.
- Rotations are serialized, and the vault's key slots are guarded for
  concurrent seal/open, so an older pass cannot report success for a key slot a
  later rotation already replaced.
- A failed rewrap after the key swap reports that the new key is already
  active and must be persisted as ROUTER_MASTER_KEY; the dashboard shows the
  same warning. A partial rewrap returns `status: "partial"` and keeps the
  previous key.
- `Vault.Rotate` to the key that is already current is a no-op, so a retried
  rotation does not push the still-needed old key out of the previous slot.

The old key in the previous slot protects rows during in-process partial
failures. After a restart the keys are reloaded from the environment, so
recovery still requires the key-persistence procedure in `README.md`.

## Verification
- `TestRotateToCurrentKeyIsNoOp`, `TestRotateRefusesToDiscardPreviousKey`,
  `TestVaultConcurrentUseDuringRotate`, `TestRewrapSessionDEKs`,
  `TestRotateVault_PartialRewrapKeepsPreviousKey`,
  `TestRotateVault_RewrapErrorReportsActiveKey`, plus the existing vault, db
  and dashboard tests.
