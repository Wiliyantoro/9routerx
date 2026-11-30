### Added
- AUD-1: admin-only `DELETE /api/audit` with optional `?before=<RFC3339>` for partial clear. Reuses `pruneAuditLogsBefore`; anonymous callers get 401/403.
- AUD-2: two-step Clear button in `AuditLogView.svelte` with confirmation, list refresh, and id/zh translations. Clearing starts a fresh hash chain.
- UI-1: hashed API keys no longer show disabled eye/copy buttons that read as broken controls; a permanent "stored hashed - rotate to copy" hint replaces them and Regenerate stays in the row menu.

### Verified already present (no code change)
- UI-2: `web/src/lib/clipboard.test.ts` already covers the textarea/execCommand fallback for non-secure contexts and the `navigator.clipboard.writeText` reject path; `handleCopy` reports success/failure via notifications.
- UI-3: `internal/handlers/dashboard/apikeys_reveal_test.go` already guards revealable=true for legacy plaintext rows and revealable=false for hash-only rows, with the NOT_REVEALABLE tooltip on the hashed row.

### Verification
- AUD-1 TDD: `TestHandleClearAuditLogs` failed with undefined `HandleClearAuditLogs`, then passed after adding Repo methods, handler and route. `TestDeleteAuditRequiresAdmin` confirms auth gating.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run ratchet:svelte` green (0 new errors, 63 baseline).
