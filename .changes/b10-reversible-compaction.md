## Added
- Reversible compaction (B10, HEADLINE). When the dashboard `reversibleCompaction`
  setting is on, the context squeezer's Pass-1 shortening becomes REVERSIBLE: an
  oversized tool output or file is parked in a process-wide TTL store under a
  compact `[9rx-ref:id]` marker (instead of permanently dropping its middle), and
  a new `get_original_context(id)` tool call returns the original bytes verbatim.
- Marker shape: `[9rx-ref:<id>]` plus a pointer to `get_original_context`. The id
  is content-derived (SHA-256), so identical content maps to the same id and a
  marker re-resolves across requests carrying the same context.
- TTL store (default 6h) with lazy eviction; a lapsed or unknown id answers with
  a clear miss so the recall tool can say "expired / not found" rather than
  serving stale or empty content.
- Default OFF via `reversibleCompaction`: unset = the historical permanent
  squeezer path, byte-identical (Pass-1 still elides the middle, no marker, no
  store write).
## Verification
- Red-first: `TestStoreAndRecall_*` / `TestSqueeze_Reversible_*` failed to build
  before the store and the reversible branch existed.
- Store: round-trip intact; unknown id = clear miss; TTL expiry = clear miss;
  marker is compact and carries the prefix; deterministic ids for same content.
- Squeezer: reversible mode parks + emits a `get_original_context` marker and the
  original is recoverable verbatim; permanent mode still loses content (OFF
  byte-identical, no marker); a fitting conversation is a no-op in either mode.
- `go vet ./...` clean; full `go test ./... -count=1` green.
