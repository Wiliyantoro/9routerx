package budget

import (
	"sync"
	"time"
)

// Reservations tracks in-flight requests against a periodic budget in this
// process (F-16). Check reads the spend already in the ledger, so N parallel
// requests all read the same number and all pass; Reserve adds the outstanding
// holds to the measured spend, decides atomically under a mutex, and on
// admission holds one unit per armed axis until the returned release runs
// (when the request ends; the usage ledger takes over from there).
type Reservations struct {
	mu    sync.Mutex
	byKey map[string]Spend
}

// NewReservations returns an empty reservation table.
func NewReservations() *Reservations {
	return &Reservations{byKey: make(map[string]Spend)}
}

// Outstanding returns the currently held units for key.
func (rs *Reservations) Outstanding(key string) Spend {
	if rs == nil {
		return Spend{}
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.byKey[key]
}

// Reserve atomically decides one request against limits given the measured
// spend, holding one unit per armed axis when admitted. It returns the
// decision (computed over spend + outstanding, with Spend reporting the real
// measured spend) and a release function that must be called when the request
// ends (nil when refused). A nil/empty key or unarmed limits admit without a
// hold.
func (rs *Reservations) Reserve(key string, limits Limits, spend Spend, now time.Time) (Decision, func()) {
	w := ResolveWindowAt(limits.Period, now, limits.WindowResetAt)
	if rs == nil || key == "" || !limits.Armed() {
		return decide(spend, limits, w.ResetAt), nil
	}
	rs.mu.Lock()
	out := rs.byKey[key]
	eff := Spend{Micros: spend.Micros + out.Micros, Tokens: spend.Tokens + out.Tokens}
	d := decide(eff, limits, w.ResetAt)
	d.Spend = spend
	if d.Refuse {
		rs.mu.Unlock()
		return d, nil
	}
	hold := Spend{}
	if limits.LimitMicros > 0 {
		hold.Micros = 1
	}
	if limits.LimitTokens > 0 {
		hold.Tokens = 1
	}
	if hold.Micros == 0 && hold.Tokens == 0 {
		rs.mu.Unlock()
		return d, func() {}
	}
	rs.byKey[key] = Spend{Micros: out.Micros + hold.Micros, Tokens: out.Tokens + hold.Tokens}
	rs.mu.Unlock()
	var once sync.Once
	return d, func() {
		once.Do(func() {
			rs.mu.Lock()
			defer rs.mu.Unlock()
			cur := rs.byKey[key]
			cur.Micros -= hold.Micros
			cur.Tokens -= hold.Tokens
			if cur.Micros <= 0 && cur.Tokens <= 0 {
				delete(rs.byKey, key)
				return
			}
			rs.byKey[key] = cur
		})
	}
}
