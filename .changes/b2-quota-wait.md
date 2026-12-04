## Added
- Quota-wait / backpressure mode (B2). When every connection in a combo is
  quota-exhausted, the request can now be held until the earliest known reset
  (bounded, default 60s) and retried, instead of returning a hard 429 immediately.
- Dashboard `quotaWaitEnabled` setting turns it on; `quotaWaitMaxSeconds` caps the
  hold (zero/negative falls back to the 60s default). Default OFF = fail-fast, the
  historical byte-identical combo-exhaustion path.
- The hold only fires on a real quota exhaustion (429) with a reset the upstream
  actually reported; a reset beyond the budget holds only up to the budget then
  429s; no reported reset fails fast rather than blocking on a guess. Wired into
  both the chat-completions and messages combo passes.
## Verification
- Red-first: `TestQuotaWaitDecision_*` failed to build before `quotaWaitDecision`
  existed.
- Decision contract (pure seam, clock-injectable): gate off = fail-fast;
  reset-in-window holds until reset; reset-beyond-budget caps at the budget then
  429; no known reset fails fast; unset max-wait falls back to 60s.
- Full `./internal/handlers/chat` suite green unchanged (existing combo-exhaustion
  + retry-after tests pin the byte-identical OFF path).
- `go vet ./...` clean; full `go test ./... -count=1` green.
