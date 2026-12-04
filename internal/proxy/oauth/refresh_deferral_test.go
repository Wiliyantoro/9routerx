// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"testing"
)

// fourWayRefreshCounters counts how many times needsFn and refreshFn run.
type fourWayCounters struct {
	needs, refresh int
}

// TestRunRefreshDeferred pins the A7 four-way contract on the oauth layer.
func TestRunRefreshDeferred(t *testing.T) {
	// Case 1: gate OFF = blocking current path, byte-identical.
	t.Run("gate_off_blocking", func(t *testing.T) {
		t.Setenv("9ROUTERX_REFRESH_DEFERRAL", "")
		ResetRefreshSlots()
		c := fourWayCounters{}
		out := RunRefreshDeferred("conn-off", false,
			func() (bool, error) { c.needs++; return true, nil },
			func() (string, error) { c.refresh++; return "tok-off", nil },
		)
		if out.Err != nil || out.Token != "tok-off" || !out.Led {
			t.Fatalf("gate off: %+v, want fresh token + Led", out)
		}
		if c.needs != 1 || c.refresh != 1 {
			t.Fatalf("gate off calls needs=%d refresh=%d, want 1/1", c.needs, c.refresh)
		}
	})

	// Case 2: gate ON + TryLock won = caller performs the exchange (fresh token).
	t.Run("gate_on_trylock_won", func(t *testing.T) {
		t.Setenv("9ROUTERX_REFRESH_DEFERRAL", "1")
		ResetRefreshSlots()
		c := fourWayCounters{}
		out := RunRefreshDeferred("conn-won", true,
			func() (bool, error) { c.needs++; return true, nil },
			func() (string, error) { c.refresh++; return "tok-fresh", nil },
		)
		if out.Err != nil || out.Token != "tok-fresh" || !out.Led {
			t.Fatalf("won: %+v, want fresh token + Led", out)
		}
		if c.needs != 1 || c.refresh != 1 {
			t.Fatalf("won calls needs=%d refresh=%d, want 1/1", c.needs, c.refresh)
		}
	})

	// Case 3: gate ON + refresh in-flight = caller #2 returns fast with its own
	// arrival credential (Led=false, no exchange) and does NOT block.
	t.Run("gate_on_inflight_defers", func(t *testing.T) {
		t.Setenv("9ROUTERX_REFRESH_DEFERRAL", "1")
		ResetRefreshSlots()
		// Simulate a refresh already in flight by taking the lock in this test.
		slot := SlotFor("conn-flight")
		slot.Mu.Lock()
		t.Cleanup(slot.Mu.Unlock)

		c := fourWayCounters{}
		out := RunRefreshDeferred("conn-flight", true,
			func() (bool, error) { c.needs++; return true, nil },
			func() (string, error) { c.refresh++; return "should-not-run", nil },
		)
		if out.Err != nil {
			t.Fatalf("deferred: err = %v, want nil", out.Err)
		}
		if out.Led {
			t.Error("deferred: Led = true, want false (caller did not perform the exchange)")
		}
		if out.Token != "" {
			t.Errorf("deferred: Token = %q, want empty (caller keeps its arrival credential)", out.Token)
		}
		if c.needs != 0 || c.refresh != 0 {
			t.Fatalf("deferred: needs=%d refresh=%d, want 0/0 (caller did not wait or run the exchange)", c.needs, c.refresh)
		}
	})
}
