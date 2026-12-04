// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package resilience

import (
	"testing"
	"time"
)

// TestOnOpenHookFiresOnOpen pins A6: the onOpen hook fires exactly when a
// breaker transitions to OPEN, carrying the provider name. Unwired (nil) must
// not panic — that is the default, opt-in-off state.
func TestOnOpenHookFiresOnOpen(t *testing.T) {
	b := BreakerFor("prov-open", BreakerOptions{FailureThreshold: 3})
	calls := 0
	var gotName string
	orig := onOpen
	onOpen = func(name string, _ time.Time) {
		calls++
		gotName = name
	}
	t.Cleanup(func() { onOpen = orig })

	for i := 0; i < b.opts.FailureThreshold; i++ {
		b.RecordFailure()
	}
	if calls != 1 {
		t.Fatalf("onOpen calls = %d, want exactly 1 on OPEN", calls)
	}
	if gotName != "prov-open" {
		t.Errorf("onOpen name = %q, want %q", gotName, "prov-open")
	}
}

// TestOnOpenNilHookSafe pins that an unwired hook does not panic when the
// breaker opens (the default opt-in-off state).
func TestOnOpenNilHookSafe(t *testing.T) {
	b := BreakerFor("prov-nil", BreakerOptions{FailureThreshold: 3})
	saved := onOpen
	onOpen = nil
	t.Cleanup(func() { onOpen = saved })
	for i := 0; i < b.opts.FailureThreshold; i++ {
		b.RecordFailure()
	}
	if b.State() != StateOpen {
		t.Fatalf("state = %v, want OPEN", b.State())
	}
}
