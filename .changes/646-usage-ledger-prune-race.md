### Fixed

- Overlapping usage-ledger prunes double-banked carryover: `PruneUsageHistory`
  read a `usageHistory` chunk outside the write transaction that folds and
  deletes it, so two prunes could hold the same chunk and both add its spend to
  `usageLedgerCarryover`, over-charging the key until a quota reset. Prunes are
  now serialised in-process, and a chunk `DELETE` that removes fewer rows than
  were folded rolls the carryover back (`errLedgerChunkStale`) so the loop
  re-reads from the same cursor instead of advancing.

### Verification

- `TestPruneUsageHistory_StaleChunkIsNotBankedTwice` (deterministic: fails on
  HEAD with usage 800, want 400; passes with the guard).
- `TestPruneUsageHistory_ConcurrentPrunesCarryOnce` (two concurrent prunes over
  many chunks: carryover equals spend exactly once, all rows gone).
- `go test ./internal/db -count=1` passes.
