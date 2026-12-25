// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"math/rand/v2"

	json "github.com/yanstd888/9routerx/internal/fastjson"
)

// weightedConn is one candidate connection's id + optional weight, as B8 reads
// them. Weight 0 = excluded; absent (nil) = egalitarian like today.
type weightedConn struct {
	id     string
	weight *int
}

// weightForConnection reads the operator's optional scheduling weight for one
// connection from its data blob (B8). A missing, empty or unparseable weight is
// nil (absent = egalitarian, weight 1); 0 excludes the connection; anything
// else is a positive integer weight.
func weightForConnection(data string) *int {
	if data == "" {
		return nil
	}
	var parsed struct {
		ScheduleWeight *float64 `json:"scheduleWeight"`
	}
	if err := json.Unmarshal([]byte(data), &parsed); err != nil {
		return nil
	}
	if parsed.ScheduleWeight == nil {
		return nil
	}
	w := int(*parsed.ScheduleWeight)
	if w < 0 {
		return nil
	}
	return &w
}

// weightedSchedule reorders candidate connections for weighted credential
// scheduling (B8) and returns the reordered list; the caller walks it head-first.
//
// Contract:
//   - Gate off -> the original order byte-identical (egalitarian priority order).
//   - A candidate with weight 0 is excluded entirely (the operator parked it out
//     of rotation) unless that would empty the pool, in which case the original
//     order stands (never drop every credential).
//   - Absent weight = weight 1, so an unweighted pool behaves exactly as today.
//   - Positive weights draw proportionally: weight 3:1 across two candidates
//     yields a 3:1 distribution over many requests (deterministic rand source,
//     no wall clock).
func weightedSchedule(cands []weightedConn, enabled bool) []weightedConn {
	if !enabled || len(cands) <= 1 {
		return cands
	}

	weights := make([]int, len(cands))
	anyWeighted := false
	for i, c := range cands {
		if c.weight == nil {
			weights[i] = 1 // absent = egalitarian
		} else {
			weights[i] = *c.weight
			anyWeighted = true
		}
	}
	if !anyWeighted {
		// Nothing is weighted: keep the historical order byte-identical.
		return cands
	}

	// Drop weight-0 candidates, but never drop the whole pool.
	kept := make([]weightedConn, 0, len(cands))
	keptWeights := make([]int, 0, len(cands))
	for i, c := range cands {
		if weights[i] <= 0 {
			continue
		}
		kept = append(kept, c)
		keptWeights = append(keptWeights, weights[i])
	}
	if len(kept) == 0 {
		return cands
	}

	total := 0
	for _, w := range keptWeights {
		total += w
	}
	pick := int(rand.IntN(total))
	acc := 0
	for i, c := range kept {
		acc += keptWeights[i]
		if pick < acc {
			// Winner first, the rest keep their stored order behind it.
			out := make([]weightedConn, 0, len(kept))
			out = append(out, c)
			for j, oc := range kept {
				if j != i {
					out = append(out, oc)
				}
			}
			return out
		}
	}
	return cands
}
