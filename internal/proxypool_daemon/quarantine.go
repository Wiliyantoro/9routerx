// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxypool_daemon

import (
	"sync"
	"time"
)

// Quarantine thresholds (from xrouter's kilo-free pattern): a proxy that
// produces this many failures of a kind is parked for the TTL.
const (
	QuarantineForbiddenHits = 2
	QuarantineNetFailHits   = 3
	QuarantineDefaultTTL    = 10 * time.Minute
	QuarantineBadProxyTTL   = 30 * time.Minute
)

// ProxyOutcome is what one request through a proxy produced.
type ProxyOutcome int

const (
	// OutcomeSuccess clears the proxy's failure counters.
	OutcomeSuccess ProxyOutcome = iota
	// OutcomeForbidden is an upstream 403 (proxy flagged / blocked).
	OutcomeForbidden
	// OutcomeNetFail is a connect timeout / reset (proxy unreachable).
	OutcomeNetFail
	// OutcomeCertVerify is a TLS certificate error (proxy MITM / bad cert).
	OutcomeCertVerify
)

// quarantineEntry is the per-proxy state.
type quarantineEntry struct {
	forbiddenHits int
	netFailHits   int
	until         time.Time
}

// Quarantine tracks per-proxy failure state and parks bad proxies for a TTL.
// It is in-memory and process-local, like the resilience breaker it mirrors.
type Quarantine struct {
	mu      sync.Mutex
	entries map[string]*quarantineEntry
	now     func() time.Time
	ttl     time.Duration
	badTTL  time.Duration
}

// NewQuarantine builds an empty quarantine with the default TTLs.
func NewQuarantine() *Quarantine {
	return &Quarantine{
		entries: map[string]*quarantineEntry{},
		now:     time.Now,
		ttl:     QuarantineDefaultTTL,
		badTTL:  QuarantineBadProxyTTL,
	}
}

// RecordResult updates a proxy's state from one outcome and reports whether the
// proxy is now quarantined.
func (q *Quarantine) RecordResult(proxyID string, outcome ProxyOutcome) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	e := q.entries[proxyID]
	if e == nil {
		e = &quarantineEntry{}
		q.entries[proxyID] = e
	}
	switch outcome {
	case OutcomeSuccess:
		e.forbiddenHits = 0
		e.netFailHits = 0
		e.until = time.Time{}
		return false
	case OutcomeForbidden:
		e.forbiddenHits++
		if e.forbiddenHits >= QuarantineForbiddenHits {
			e.until = q.now().Add(q.ttl)
		}
	case OutcomeNetFail:
		e.netFailHits++
		if e.netFailHits >= QuarantineNetFailHits {
			e.until = q.now().Add(q.ttl)
		}
	case OutcomeCertVerify:
		// A cert failure is a hard signal the proxy is misbehaving: park it for
		// the longer bad-proxy TTL immediately.
		e.until = q.now().Add(q.badTTL)
	}
	return !e.until.IsZero() && q.now().Before(e.until)
}

// IsQuarantined reports whether a proxy is currently parked.
func (q *Quarantine) IsQuarantined(proxyID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	e := q.entries[proxyID]
	if e == nil || e.until.IsZero() {
		return false
	}
	return q.now().Before(e.until)
}

// Filter removes quarantined proxies from a candidate list, preserving order.
func (q *Quarantine) Filter(candidates []string) []string {
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if !q.IsQuarantined(c) {
			out = append(out, c)
		}
	}
	return out
}
