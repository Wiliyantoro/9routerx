// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import "time"

// quotaWaitMaxSecondsDefault is the default bound on how long quota-wait holds a
// request before giving up and surfacing the 429. Configurable via
// QuotaWaitMaxSeconds; a non-positive value falls back to this.
const quotaWaitMaxSecondsDefault = 60 * time.Second

// quotaWaitConfig is the resolved B2 knob carried through the combo pass. A nil
// *quotaWaitConfig means the knob is off and the caller must not wait.
type quotaWaitConfig struct {
	maxWait time.Duration
}

// quotaWaitInput is everything the backpressure decision needs. Kept as a struct
// so adding a field does not change the seam's arity for tests.
type quotaWaitInput struct {
	// Enabled is the operator's quotaWaitEnabled setting. False = fail-fast,
	// the historical byte-identical path.
	Enabled bool
	// MaxWait bounds how long the request may be held. Zero/negative falls back
	// to quotaWaitMaxSecondsDefault.
	MaxWait time.Duration
	// Earliest is the soonest known quota reset among the exhausted connections,
	// or the zero time when no candidate reported one.
	Earliest time.Time
	// Now is the decision instant (injectable for clock-fake tests).
	Now time.Time
	// RateLimited records that the exhaustion was a 429 (quota), not another
	// upstream failure class — quota-wait only applies to quota exhaustion.
	RateLimited bool
}

// quotaWaitOutcome is the backpressure decision: whether to hold the request and
// the instant to release it at. When Hold is false the caller returns the 429
// immediately (fail-fast, the historical path).
type quotaWaitOutcome struct {
	Hold  bool
	Until time.Time
}

// quotaWaitDecision is the pure backpressure decision behind B2.
//
// Contract (mirrors the tests):
//   - Gate off -> never hold. The combo-exhaustion path returns the 429 exactly
//     as it always did, byte-identical.
//   - Gate on + a known reset inside the budget -> hold until the reset, then
//     retry the pass once.
//   - Gate on + a reset beyond the budget -> hold only up to the budget, then 429
//     (the spec caps the wait; it never blocks for a 5-minute reset).
//   - Gate on + no known reset -> cannot wait intelligently, fail fast to 429
//     rather than blocking on a guess.
//
// The hold target is min(resetIn, maxWait) measured from Now, clamped to a
// positive duration so a reset already in the past never holds.
func quotaWaitDecision(in quotaWaitInput) quotaWaitOutcome {
	if !in.Enabled || !in.RateLimited {
		return quotaWaitOutcome{}
	}
	if in.Earliest.IsZero() {
		// No candidate reported a reset: waiting is a guess.
		return quotaWaitOutcome{}
	}

	maxWait := in.MaxWait
	if maxWait <= 0 {
		maxWait = quotaWaitMaxSecondsDefault
	}

	resetIn := in.Earliest.Sub(in.Now)
	if resetIn <= 0 {
		// Reset already elapsed (clock drift, stale row): nothing to wait for.
		return quotaWaitOutcome{}
	}

	held := resetIn
	if held > maxWait {
		held = maxWait
	}
	return quotaWaitOutcome{Hold: true, Until: in.Now.Add(held)}
}
