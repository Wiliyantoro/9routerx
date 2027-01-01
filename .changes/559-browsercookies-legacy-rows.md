### Fixed
- Legacy Chromium cookie tables without `has_expires`/`expires_utc` are read again: the fallback query returns four columns, and the reader now scans that same shape instead of expecting six and dropping every row. Scan errors fail the read rather than hiding a broken jar.

### Verification
- `go test ./internal/browsercookies` locally on Windows, including `TestReadChromiumRowsReadsOldTableWithoutExpiryColumns`; CI covers Linux.
