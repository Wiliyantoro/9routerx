## Added
- Complexity routing strategy (B6), the 14th combo strategy. When an operator
  selects "complexity" for a combo, the ladder is ordered by prompt complexity:
  a light turn (short text, no image, no tools) floats the CHEAP entry to the
  front, saving cost; a heavy turn (an image, tools, or a long technical prompt)
  floats a CAPABLE entry first, because a cheap text-only model would fail it.
- Cost comes from the pricing table (`strategyCostPer1M`); the capability signal
  is free-tier membership (`pricing.IsFreeModel`) — free models are the cheap
  text-only entries that cannot serve a heavy turn. Ties keep the operator's
  stored order (stable sort), so the strategy never silently reorders when it
  has no signal.
- Default OFF in effect: the strategy only acts when selected for a combo, so an
  operator who never picks it sees zero change. Parity across both dispatch
  lanes: `routeComboModels` serves both the chat-completions and messages paths.
## Verification
- Red-first: `TestComplexityOrder_*` failed to build before `ComplexityOrder`
  existed.
- Light prompt prefers cheap; heavy prompt (long + code + tools) prefers
  capable; image counts as heavy even when short; single candidate is a no-op;
  tie keeps stored order.
- `go vet ./...` clean; full `go test ./... -count=1` green.
