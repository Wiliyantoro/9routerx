// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxypool_daemon

import (
	"testing"
	"time"
)

// fakeClock is a settable clock for the quarantine TTL tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestQuarantine() (*Quarantine, *fakeClock) {
	clk := &fakeClock{t: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	q := NewQuarantine()
	q.now = clk.now
	return q, clk
}

func TestQuarantineForbiddenThreshold(t *testing.T) {
	q, _ := newTestQuarantine()
	if q.RecordResult("p1", OutcomeForbidden) {
		t.Error("one forbidden hit must not quarantine")
	}
	if !q.RecordResult("p1", OutcomeForbidden) {
		t.Error("two forbidden hits must quarantine")
	}
	if !q.IsQuarantined("p1") {
		t.Error("p1 must be quarantined")
	}
}

func TestQuarantineNetFailThreshold(t *testing.T) {
	q, _ := newTestQuarantine()
	for i := 0; i < 2; i++ {
		if q.RecordResult("p2", OutcomeNetFail) {
			t.Errorf("net-fail hit %d must not quarantine yet", i+1)
		}
	}
	if !q.RecordResult("p2", OutcomeNetFail) {
		t.Error("third net-fail must quarantine")
	}
}

func TestQuarantineTTLExpiry(t *testing.T) {
	q, clk := newTestQuarantine()
	q.RecordResult("p3", OutcomeForbidden)
	q.RecordResult("p3", OutcomeForbidden)
	if !q.IsQuarantined("p3") {
		t.Fatal("p3 should be quarantined")
	}
	clk.advance(QuarantineDefaultTTL + time.Second)
	if q.IsQuarantined("p3") {
		t.Error("p3 should be released after the TTL")
	}
}

func TestQuarantineSuccessResets(t *testing.T) {
	q, _ := newTestQuarantine()
	q.RecordResult("p4", OutcomeForbidden)
	q.RecordResult("p4", OutcomeSuccess) // reset
	if q.RecordResult("p4", OutcomeForbidden) {
		t.Error("after a success reset, one more forbidden must not quarantine")
	}
}

func TestQuarantineCertVerifyImmediate(t *testing.T) {
	q, _ := newTestQuarantine()
	if !q.RecordResult("p5", OutcomeCertVerify) {
		t.Error("a cert-verify failure must quarantine immediately")
	}
}

func TestQuarantineFilter(t *testing.T) {
	q, _ := newTestQuarantine()
	q.RecordResult("bad", OutcomeCertVerify)
	got := q.Filter([]string{"good", "bad"})
	if len(got) != 1 || got[0] != "good" {
		t.Errorf("Filter = %v, want [good]", got)
	}
}
