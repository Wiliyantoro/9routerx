## Fixed
- The semaphore registry now reference-counts gates so a gate obtained from
  `gateFor` cannot be deleted by a concurrent `cleanupGate` before the caller
  locks it. That window could create two gates for one key, doubling the
  per-account concurrency cap and stranding queued waiters on the orphan gate.

## Verification
- `TestCleanupGateKeepsReferencedGate`,
  `TestAcquireConcurrentRespectsCap`
