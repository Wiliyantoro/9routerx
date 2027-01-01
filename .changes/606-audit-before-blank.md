### Fixed

- `DELETE /api/audit?before=` (a present but blank cutoff) returns 400 instead of falling into the full-wipe branch and clearing the entire audit trail.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/handlers/dashboard -run TestHandleClearAuditLogs -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/handlers/dashboard`

