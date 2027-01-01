## Fixed
- `9routerx reset-2fa` now reads the dashboard password hash from the `password`
  settings key, the key the dashboard actually stores it under. Before this, the
  hash always read as empty and the recovery command refused with "no dashboard
  password hash stored", so a lost authenticator could never be recovered.
- The reset runs inside the settings write lock and refuses if the dashboard
  password or the TOTP enrollment changed while the password prompt was open,
  so a concurrent change is not silently overwritten.
- The settings read-merge-write cycle now runs inside a SQLite
  `BEGIN IMMEDIATE` transaction, so a save from another process (the gateway,
  a second CLI) cannot interleave between the merge's read and write and lose
  its keys.
- The success and already-cleared messages tell the operator to restart the
  running gateway: it caches the enabled enrollment in memory and keeps
  enforcing it until restart.

## Verification
- `TestDashboardPasswordHash` covers the stored key, a missing key and a
  non-string value.
- `TestApplyTOTPReset` covers clearing, already-cleared, password changed while
  prompting and enrollment changed while prompting.
- `TestUpdateSettingsWaitsForOtherProcessWrite` holds SQLite's write lock from a
  second connection and checks the merge waits and keeps the other writer's
  keys.
