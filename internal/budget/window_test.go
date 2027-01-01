// 9RouterX — source port and modifications by https://github.com/yanstd888/
package budget

import (
	"context"
	"testing"
	"time"
)

func TestResolveWindowAt(t *testing.T) {
	// Fixed instants so the anchored windows are deterministic: Wednesday
	// 2026-11-04, and a provider window that ends at 14:00 UTC.
	now := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	resetAt := time.Date(2026, 11, 4, 14, 0, 0, 0, time.UTC)

	t.Run("no vendor window keeps the calendar window", func(t *testing.T) {
		for _, p := range []Period{PeriodDaily, PeriodWeekly, PeriodMonthly, PeriodTotal, "yerly", ""} {
			if got, want := ResolveWindowAt(p, now, time.Time{}), ResolveWindow(p, now); got != want {
				t.Fatalf("ResolveWindowAt(%q, no anchor) = %+v, want calendar %+v", p, got, want)
			}
		}
	})

	t.Run("daily window ends at the vendor reset", func(t *testing.T) {
		w := ResolveWindowAt(PeriodDaily, now, resetAt)
		if w.Since != "2026-11-03T14:00:00Z" || w.Until != "2026-11-04T14:00:00Z" {
			t.Fatalf("window = %+v, want [2026-11-03T14:00Z, 2026-11-04T14:00Z)", w)
		}
		if !w.ResetAt.Equal(resetAt) {
			t.Fatalf("ResetAt = %v, want %v", w.ResetAt, resetAt)
		}
	})

	t.Run("breach before the reset stays in one window", func(t *testing.T) {
		at9 := ResolveWindowAt(PeriodDaily, now, resetAt)
		at11 := ResolveWindowAt(PeriodDaily, now.Add(2*time.Hour), resetAt)
		if at9 != at11 {
			t.Fatalf("09:00 window %+v != 11:00 window %+v", at9, at11)
		}
	})

	t.Run("the reset starts a count from zero", func(t *testing.T) {
		w := ResolveWindowAt(PeriodDaily, resetAt, resetAt)
		if w.Since != "2026-11-04T14:00:00Z" {
			t.Fatalf("Since = %q, want the reset instant 2026-11-04T14:00:00Z", w.Since)
		}
		after := ResolveWindowAt(PeriodDaily, resetAt.Add(time.Minute), resetAt)
		if after.Since != w.Since {
			t.Fatalf("Since after reset = %q, want %q", after.Since, w.Since)
		}
	})

	t.Run("weekly and monthly align to the same anchor", func(t *testing.T) {
		wk := ResolveWindowAt(PeriodWeekly, now, resetAt)
		if wk.Since != "2026-10-28T14:00:00Z" || wk.Until != "2026-11-04T14:00:00Z" {
			t.Fatalf("weekly window = %+v", wk)
		}
		mo := ResolveWindowAt(PeriodMonthly, now, time.Date(2026, 10, 15, 10, 0, 0, 0, time.UTC))
		if mo.Since != "2026-10-15T10:00:00Z" || mo.Until != "2026-11-15T10:00:00Z" {
			t.Fatalf("monthly window = %+v", mo)
		}
	})

	t.Run("total stays unbounded", func(t *testing.T) {
		if got := ResolveWindowAt(PeriodTotal, now, resetAt); got != (Window{}) {
			t.Fatalf("total window = %+v, want zero", got)
		}
	})

	t.Run("a stale anchor still contains now", func(t *testing.T) {
		// The vendor reset time is in the past: the grid must advance past it
		// instead of returning a window that ends before now.
		for _, tt := range []struct {
			period Period
			after  time.Duration
		}{
			{PeriodDaily, 25 * time.Hour},
			{PeriodDaily, 3*24*time.Hour + 12*time.Hour},
			{PeriodWeekly, 25 * time.Hour},
			{PeriodWeekly, 3*24*time.Hour + 12*time.Hour},
			{PeriodMonthly, 40 * 24 * time.Hour},
		} {
			at := resetAt.Add(tt.after)
			w := ResolveWindowAt(tt.period, at, resetAt)
			since, err := time.Parse(time.RFC3339, w.Since)
			if err != nil {
				t.Fatalf("%s + %v: Since %q: %v", tt.period, tt.after, w.Since, err)
			}
			until, err := time.Parse(time.RFC3339, w.Until)
			if err != nil {
				t.Fatalf("%s + %v: Until %q: %v", tt.period, tt.after, w.Until, err)
			}
			if at.Before(since) || !at.Before(until) {
				t.Errorf("%s + %v: window [%s, %s) does not contain now", tt.period, tt.after, w.Since, w.Until)
			}
		}
	})
}

// fakeLedger answers with f.spend only when the window starts at or before the
// recorded spend, so a window that rolled past it reads zero.
type fakeLedger struct {
	spend  Spend
	at     string
	asked  string
	rawKey string
}

func (f *fakeLedger) SpendForKeySince(_ context.Context, rawKey, since string) (Spend, error) {
	f.asked, f.rawKey = since, rawKey
	if since <= f.at {
		return f.spend, nil
	}
	return Spend{}, nil
}

func TestCheckAnchoredWindow(t *testing.T) {
	resetAt := time.Date(2026, 11, 4, 14, 0, 0, 0, time.UTC)
	spentAt := "2026-11-04T11:00:00Z"
	limits := Limits{LimitMicros: 1000, Period: PeriodDaily, HardCutoff: true, WindowResetAt: resetAt}
	ledger := &fakeLedger{spend: Spend{Micros: 1001}, at: spentAt}

	mid := Check(context.Background(), ledger, "sk-test", limits, time.Date(2026, 11, 4, 11, 0, 0, 0, time.UTC))
	if !mid.Refuse || mid.Axis != "cost" {
		t.Fatalf("mid-window decision = %+v, want a cost refusal", mid)
	}
	if ledger.asked != "2026-11-03T14:00:00Z" {
		t.Fatalf("measured since %q, want the anchored window start", ledger.asked)
	}

	after := Check(context.Background(), ledger, "sk-test", limits, resetAt.Add(time.Minute))
	if after.Refuse || after.Spend != (Spend{}) {
		t.Fatalf("after reset decision = %+v, want an empty count", after)
	}

	calendar := Check(context.Background(), ledger, "sk-test", Limits{LimitMicros: 1000, Period: PeriodDaily, HardCutoff: true},
		time.Date(2026, 11, 4, 11, 0, 0, 0, time.UTC))
	if !calendar.Refuse || ledger.asked != "2026-11-04T00:00:00Z" {
		t.Fatalf("calendar decision = %+v since %q, want midnight", calendar, ledger.asked)
	}
}
