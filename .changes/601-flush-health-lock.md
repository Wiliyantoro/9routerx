### Fixed

- `Tracker.FlushHealth` prunes and snapshots the health rings under the tracker mutex, then persists them outside it. Previously the store write ran while the mutex was held, stalling `RecordOutcome`, `IsCooling` and `HealthSnapshot` for every request. A blocking-store test proves a concurrent read completes while the save is in flight.

### Verification

- `go test ./internal/freeresilience -run TestFlushHealthDoesNotHoldTrackerLockDuringSave -count=1`
- `go test ./internal/freeresilience -count=1`
- `go vet ./internal/freeresilience`
