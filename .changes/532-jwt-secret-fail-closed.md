## Fixed
- The gateway now refuses to boot with an empty JWT signing secret instead of
  failing open. An empty key is a known key: HS256 with `""` yields forgeable
  session cookies. `Config.Validate` rejects it.
- A generated secret is written to a private temp file, synced, and only then
  published with an atomic hard link, so a key that was not persisted can never
  be used for signing. A concurrent first boot adopts the key the winning
  process committed.
- The data directory is synced after publishing (except on Windows, which
  cannot sync a directory handle).
- An existing empty `jwt-secret` file is no longer overwritten: its permissions
  belong to the operator, and `Validate` explains how to recover.
- `auth.Secret` keeps the last valid secret when a later config reload yields
  none, so a blanked file does not invalidate sessions signed at startup.

## Verification
- `TestValidateRejectsEmptyJWTSecret`, `TestLoadJWTSecret_RefusesEmptyFile`,
  `TestLoadJWTSecret_PersistsGeneratedKey`,
  `TestLoadJWTSecret_ConcurrentBootsAgree`,
  `TestLoadJWTSecret_RefusesUnreadablePath`,
  `TestLoadJWTSecret_ReusesFileVerbatim`,
  `TestLoadJWTSecret_AcceptsStrongSecret`, `TestSecretKeepsLastValidValue`
