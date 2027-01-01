## Fixed
- TOTP settings updates share one mutex around every read-modify-write (login TOTP step record, backup-code burn, enroll verify, disable). Concurrent writers can no longer restore a burned backup code or an already-used TOTP step with a stale snapshot.

## Verification
- `go test ./internal/handlers/dashboard -run TestTOTPConfig_ConcurrentTOTPAndBackupBurnKeepBoth -count=3`
- `go test ./internal/handlers/dashboard -count=1`
- `go vet ./internal/handlers/dashboard/`
