package budget

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// F-16: 100 parallel requests against a 50-unit budget admit exactly 50 —
// the reservation closes the check-then-act window where every request read
// the same ledger spend and passed.
func TestReserveConcurrentAdmitsExactlyBudget(t *testing.T) {
	rs := NewReservations()
	limits := Limits{Period: PeriodDaily, LimitTokens: 50, HardCutoff: true}
	now := time.Now()
	var admitted atomic.Int64
	var wg sync.WaitGroup
	releases := make(chan func(), 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, release := rs.Reserve("sk-test", limits, Spend{}, now)
			if d.Refuse {
				return
			}
			admitted.Add(1)
			releases <- release
		}()
	}
	wg.Wait()
	close(releases)
	if got := admitted.Load(); got != 50 {
		t.Fatalf("admitted = %d, want exactly 50", got)
	}
	if out := rs.Outstanding("sk-test"); out.Tokens != 50 {
		t.Fatalf("outstanding tokens = %d, want 50 held", out.Tokens)
	}
	// Releasing every hold returns the table to empty and reopens admission.
	for r := range releases {
		if r != nil {
			r()
		}
	}
	if out := rs.Outstanding("sk-test"); out.Micros != 0 || out.Tokens != 0 {
		t.Fatalf("outstanding after release = %+v, want zero", out)
	}
	d, release := rs.Reserve("sk-test", limits, Spend{}, now)
	if d.Refuse {
		t.Fatal("admission refused after all holds were released")
	}
	if release != nil {
		release()
	}
}

// F-16: the decision reports the real measured spend, and a measured spend at
// the ceiling is refused without holding anything.
func TestReserveRefusesAtCeilingAndReportsMeasuredSpend(t *testing.T) {
	rs := NewReservations()
	limits := Limits{Period: PeriodDaily, LimitMicros: 1000, HardCutoff: true}
	now := time.Now()
	d, release := rs.Reserve("sk-full", limits, Spend{Micros: 1000}, now)
	if !d.Refuse {
		t.Fatal("Reserve admitted a request at the budget ceiling")
	}
	if d.Spend.Micros != 1000 {
		t.Fatalf("decision spend = %d, want the measured 1000", d.Spend.Micros)
	}
	if release != nil {
		t.Fatal("refused request returned a release func")
	}
	if out := rs.Outstanding("sk-full"); out.Micros != 0 {
		t.Fatalf("outstanding = %d after a refusal, want 0", out.Micros)
	}
}
