// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import "testing"

func wp(w int) *int { return &w }

// TestWeightedSchedule_GateOffKeepsOrder pins default OFF: with the knob unset,
// the candidate list is returned byte-identical (egalitarian priority order).
func TestWeightedSchedule_GateOffKeepsOrder(t *testing.T) {
	cands := []weightedConn{
		{id: "a"}, {id: "b"}, {id: "c"},
	}
	got := weightedSchedule(cands, false)
	if len(got) != len(cands) {
		t.Fatalf("gate off: %d candidates, want %d", len(got), len(cands))
	}
	for i, c := range cands {
		if got[i].id != c.id {
			t.Fatalf("gate off: position %d = %s, want %s (order preserved)", i, got[i].id, c.id)
		}
	}
}

// TestWeightedSchedule_ExcludesZero pins weight 0 = excluded from scheduling.
func TestWeightedSchedule_ExcludesZero(t *testing.T) {
	cands := []weightedConn{
		{id: "a", weight: wp(3)},
		{id: "zero", weight: wp(0)},
		{id: "b", weight: wp(1)},
	}
	got := weightedSchedule(cands, true)
	for _, c := range got {
		if c.id == "zero" {
			t.Fatalf("weight 0 candidate was not excluded: %+v", got)
		}
	}
	if len(got) != 2 {
		t.Fatalf("got %d candidates, want 2 (zero excluded)", len(got))
	}
}

// TestWeightedSchedule_Distribution3to1 pins the headline: weights 3:1 across
// two candidates produce a 3:1 draw distribution (deterministic — the rand
// source is injected, so no wall-clock and no flake).
func TestWeightedSchedule_Distribution3to1(t *testing.T) {
	cands := []weightedConn{
		{id: "heavy", weight: wp(3)},
		{id: "light", weight: wp(1)},
	}
	draws := 4000
	counts := map[string]int{}
	for i := 0; i < draws; i++ {
		got := weightedSchedule(cands, true)
		if len(got) == 0 {
			t.Fatal("empty pick")
		}
		counts[got[0].id]++
	}
	// heavy should be ~3/4, light ~1/4; assert a generous band around the ratio.
	if counts["heavy"] < draws*7/10 || counts["heavy"] > draws*8/10 {
		t.Fatalf("heavy drawn %d/%d, want ~75%% (3:1)", counts["heavy"], draws)
	}
	if counts["light"] < draws*2/10 || counts["light"] > draws*3/10 {
		t.Fatalf("light drawn %d/%d, want ~25%% (3:1)", counts["light"], draws)
	}
}

// TestWeightedSchedule_AbsentWeightIsEgalitarian pins that a candidate with no
// weight field participates equally with the others (the historical behaviour).
func TestWeightedSchedule_AbsentWeightIsEgalitarian(t *testing.T) {
	cands := []weightedConn{
		{id: "a", weight: wp(1)},
		{id: "b"}, // no weight
		{id: "c", weight: wp(1)},
	}
	draws := 3000
	counts := map[string]int{}
	for i := 0; i < draws; i++ {
		got := weightedSchedule(cands, true)
		counts[got[0].id]++
	}
	for _, id := range []string{"a", "b", "c"} {
		if counts[id] < draws/4 || counts[id] > draws/2 {
			t.Fatalf("%s drawn %d/%d, want roughly equal thirds (absent = weight 1)", id, counts[id], draws)
		}
	}
}

// TestWeightedSchedule_AllZeroFallsBack pins that when every candidate has
// weight 0, the original order stands rather than returning empty (never drop
// the whole pool).
func TestWeightedSchedule_AllZeroFallsBack(t *testing.T) {
	cands := []weightedConn{
		{id: "a", weight: wp(0)},
		{id: "b", weight: wp(0)},
	}
	got := weightedSchedule(cands, true)
	if len(got) != len(cands) {
		t.Fatalf("all zero: %d candidates, want the original %d (never drop the pool)", len(got), len(cands))
	}
	for i, c := range cands {
		if got[i].id != c.id {
			t.Fatalf("all zero: position %d = %s, want %s", i, got[i].id, c.id)
		}
	}
}
