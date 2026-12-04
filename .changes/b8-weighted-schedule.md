## Added
- Weighted credential scheduling (B8). With the dashboard
  `weightedCredentialScheduling` setting on, connections are drawn proportionally
  to an operator-assigned per-connection weight (`data.scheduleWeight`): weight
  3:1 across two candidates yields a 3:1 draw distribution over many requests.
- Weight 0 excludes a connection from rotation (the operator parked it out);
  absent weight = egalitarian (weight 1), so an unweighted pool behaves exactly
  as today. If every candidate is weight 0 the original order stands — never drop
  the whole credential pool.
- Default OFF: unset = the historical egalitarian priority order, byte-identical.
## Verification
- Red-first: `TestWeightedSchedule_*` failed to build before `weightedSchedule`
  existed.
- Gate off = order preserved byte-identical; weight 0 excluded; absent weight =
  egalitarian; 3:1 draws ~3:1 (deterministic rand, no wall clock); all-zero falls
  back to the original order.
- `go vet ./...` clean; full `go test ./... -count=1` green.
