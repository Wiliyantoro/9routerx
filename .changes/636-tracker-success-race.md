### Fixed

- Free-tier limit events that finish classifying after a later success no longer re-apply a stale cooldown or persist one.

### Verification

- `go test ./internal/freeresilience -count=1`
- `TestSuccessDuringClassificationWinsOverLimitEvent`
