// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"testing"
	"time"
)

// TestQuotaWaitDecision pins the B2 backpressure contract at the pure decision
// seam (no I/O): given the earliest known quota reset among exhausted
// connections, decide whether to hold the request and for how long.

// enabledByDefault: with the knob off, fail-fast — never wait, the historical
// byte-identical path.
func TestQuotaWaitDecision_GateOffIsFailFast(t *testing.T) {
	now := time.Now()
	got := quotaWaitDecision(quotaWaitInput{
		Enabled:     false,
		MaxWait:     60 * time.Second,
		Earliest:    now.Add(30 * time.Second),
		Now:         now,
		RateLimited: true,
	})
	if got.Hold {
		t.Fatalf("gate off: Hold = true, want fail-fast (no hold): %+v", got)
	}
}

// resetInWindow: knob on, reset inside the max-wait budget -> hold until reset.
func TestQuotaWaitDecision_HoldsUntilReset(t *testing.T) {
	now := time.Now()
	reset := now.Add(20 * time.Second)
	got := quotaWaitDecision(quotaWaitInput{
		Enabled:     true,
		MaxWait:     60 * time.Second,
		Earliest:    reset,
		Now:         now,
		RateLimited: true,
	})
	if !got.Hold {
		t.Fatalf("reset in window: Hold = false, want hold: %+v", got)
	}
	if !got.Until.After(now) {
		t.Fatalf("reset in window: Until = %v, want a future instant (~reset)", got.Until)
	}
	// Hold target should be the reset instant, not the max-wait budget.
	if got.Until.Sub(now) > 60*time.Second {
		t.Fatalf("Until = %v after now, want ~20s (the reset), got %+v", got.Until.Sub(now), got)
	}
}

// resetBeyondBudget: knob on, reset past the max-wait budget -> hold only up to
// the cap, then 429. The spec bounds the wait at max seconds; it must never hold
// for the full reset window.
func TestQuotaWaitDecision_CapsAtMaxWait(t *testing.T) {
	now := time.Now()
	got := quotaWaitDecision(quotaWaitInput{
		Enabled:     true,
		MaxWait:     10 * time.Second,
		Earliest:    now.Add(5 * time.Minute),
		Now:         now,
		RateLimited: true,
	})
	if !got.Hold {
		t.Fatalf("reset beyond budget: Hold = false, want hold up to the cap: %+v", got)
	}
	held := got.Until.Sub(now)
	if held > 10*time.Second+time.Second {
		t.Fatalf("held %v, want <= maxWait (10s): %+v", held, got)
	}
	if held < 9*time.Second {
		t.Fatalf("held %v, want the full cap (~10s) before 429: %+v", held, got)
	}
}

// noKnownReset: knob on but no reset instant is known -> cannot wait
// intelligently, fail fast to 429 rather than blocking on a guess.
func TestQuotaWaitDecision_NoResetFailsFast(t *testing.T) {
	now := time.Now()
	got := quotaWaitDecision(quotaWaitInput{
		Enabled:     true,
		MaxWait:     60 * time.Second,
		Earliest:    time.Time{}, // zero = no candidate reported a reset
		Now:         now,
		RateLimited: true,
	})
	if got.Hold {
		t.Fatalf("no reset known: Hold = true, want fail-fast: %+v", got)
	}
}

// maxWaitDefault: a non-positive MaxWait falls back to the 60s default rather
// than disabling the wait or blocking forever.
func TestQuotaWaitDecision_MaxWaitDefaultsTo60s(t *testing.T) {
	now := time.Now()
	reset := now.Add(45 * time.Second)
	got := quotaWaitDecision(quotaWaitInput{
		Enabled:     true,
		MaxWait:     0, // unset -> 60s default
		Earliest:    reset,
		Now:         now,
		RateLimited: true,
	})
	if !got.Hold {
		t.Fatalf("maxWait unset + reset in 45s: Hold = false, want hold: %+v", got)
	}
	if got.Until.Sub(now) > 60*time.Second+time.Second {
		t.Fatalf("Until = %v after now, want <= 60s default: %+v", got.Until.Sub(now), got)
	}
}
