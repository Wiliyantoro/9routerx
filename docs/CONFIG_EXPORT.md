# Configuration export and restore

The dashboard's JSON export (`GET /api/settings/database`, the `Export` button in
Settings) is a **configuration export**, not a full backup. It is meant to move
an install's configuration between machines or to recover from a bad settings
change; the SQLite snapshot (`VACUUM INTO`, taken by the automatic backup and by
the pre-import / pre-restore snapshots described below) is the full backup.

## What the JSON export carries

The payload is marked with `"format": "9routerx-export"`, `"version": 1` and
`"kind": "config-export"`, and lists what it deliberately leaves out under
`"excluded"`.

Included:

- `settings` (sanitized — see below)
- `providerConnections` and the sealed `connectionSecrets` slots
- `providerNodes`, `proxyPools`
- `apiKeys` and their per-key model access rows
- `combos`
- `modelAliases`, `customModels`, `mitmAlias`, `pricing` (the `kv` scopes)

Not included (kept live on restore, and listed in `excluded`):

- usage history, request details, audit log, security log
- dashboard tokens, plans, teams, guardrails
- sessions, batches/files
- the TOTP enrollment (secret and backup-code hashes)
- tunnel / Cloudflare / Tailscale credentials

## Secrets

The JSON export strips the dashboard password, `oidcClientSecret`, `jwtSecret`,
the TOTP enrollment (`totp`) and the tunnel / Cloudflare / Tailscale credentials
(`tunnelToken`, `tunnelCfApiToken`, `tailscaleAuthKey`). A restore keeps the
live values for those keys when the payload does not carry them, so restoring a
config export on the same machine does not reset the password or disable 2FA.

At-rest plaintext of provider credentials is a separate topic (`ROUTER_MASTER_KEY`
and the credential vault); see the Security page.

## Import and restore safety

- An import payload is validated **before** any table is wiped: an empty
  payload, a payload with a foreign `format`, a newer `version`, or one with no
  recognised section is refused with a 400 and the database is left untouched.
- A payload without a `settings` section keeps the live settings row.
- Malformed limit values (negative, fractional or string) in `apiKeys`,
  `providerNodes` and `combos` are refused instead of being coerced to `0`
  (= unlimited).
- The import response reports per-section counts: `accepted`, `skipped` and
  `duplicates`.
- A real import takes a `VACUUM INTO` snapshot first (`pre-import-*.sqlite`
  under the data directory's `backups/`) and returns its path as `snapshot`.
- A SQLite restore pairs columns **by name** (intersection of live and backup
  columns), runs `PRAGMA integrity_check` on the backup before touching live
  data, takes a `pre-restore-*.sqlite` snapshot, and reports skipped tables,
  skipped columns and live-only tables. A table with no column names in common
  fails the restore with a report naming both column lists; the transaction
  rolls back.

## Automatic backups

- Backup file names include a nanosecond + sequence suffix, so two backups in
  the same second do not collide.
- The status separates `lastAttemptAt` from `lastSuccessAt`; a failed attempt no
  longer postpones the next try by a full interval, and a JSON export failure
  is recorded as `partial` with the error instead of a clean success.
- `intervalHours` must be at least 1.
- A schema-changing bootstrap on an existing database writes a
  `pre-migrate-*.sqlite` snapshot first, refuses a database stamped with a newer
  `schemaVersion`, and runs the whole bootstrap in one `BEGIN IMMEDIATE`
  transaction.
