// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import "testing"

// TestContextWindowFallback_GateOffNeverReroutes pins default OFF: with the knob
// unset, a request that would overflow the first candidate is NOT rerouted — the
// historical byte-identical path.
func TestContextWindowFallback_GateOffNeverReroutes(t *testing.T) {
	estTokens := 50000
	cands := []candidateWindow{
		{entry: "small/model", window: 8192},
		{entry: "big/model", window: 1000000},
	}
	idx, ok := contextWindowFallback(cands, estTokens, false)
	if ok {
		t.Fatalf("gate off: rerouted to %d (%s), want no reroute", idx, cands[idx].entry)
	}
}

// TestContextWindowFallback_OverflowSkipsToFit pins the headline: a request that
// overflows the small candidate skips to the big-window one.
func TestContextWindowFallback_OverflowSkipsToFit(t *testing.T) {
	estTokens := 50000
	cands := []candidateWindow{
		{entry: "small/model", window: 8192},
		{entry: "big/model", window: 1000000},
	}
	idx, ok := contextWindowFallback(cands, estTokens, true)
	if !ok || cands[idx].entry != "big/model" {
		t.Fatalf("overflow: idx=%d ok=%v, want big/model", idx, ok)
	}
}

// TestContextWindowFallback_FitsStaysAtFirst pins that a request which fits the
// first candidate does NOT reroute — the cheap entry stays in front.
func TestContextWindowFallback_FitsStaysAtFirst(t *testing.T) {
	estTokens := 1000
	cands := []candidateWindow{
		{entry: "small/model", window: 8192},
		{entry: "big/model", window: 1000000},
	}
	idx, ok := contextWindowFallback(cands, estTokens, true)
	if ok {
		t.Fatalf("fits: rerouted to %q, want no reroute (first candidate fits)", cands[idx].entry)
	}
}

// TestContextWindowFallback_NoWindowCannotJudge pins that a candidate whose
// catalog declares no window is not treated as fitting or overflowing — it is
// skipped in the fit search, and if it is the ONLY candidate there is no reroute.
func TestContextWindowFallback_NoWindowCannotJudge(t *testing.T) {
	estTokens := 50000
	cands := []candidateWindow{
		{entry: "unknown/model", window: 0},
	}
	idx, ok := contextWindowFallback(cands, estTokens, true)
	if ok {
		t.Fatalf("no window: rerouted to %q, want no reroute (cannot judge)", cands[idx].entry)
	}
}

// TestContextWindowFallback_NoneFitIsNoReroute pins that when every candidate
// overflows, there is no reroute target — the loop falls through to the normal
// exhaustion path rather than forcing an unfit candidate.
func TestContextWindowFallback_NoneFitIsNoReroute(t *testing.T) {
	estTokens := 2_000_000
	cands := []candidateWindow{
		{entry: "small/model", window: 8192},
		{entry: "mid/model", window: 200000},
	}
	idx, ok := contextWindowFallback(cands, estTokens, true)
	if ok {
		t.Fatalf("none fit: rerouted to %q, want no reroute", cands[idx].entry)
	}
}
