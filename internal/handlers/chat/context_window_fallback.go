// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"strings"

	"github.com/yanstd888/9routerx/internal/log"
)

// candidateWindow is one combo member's context window, as the fallback loop
// sees it. window <= 0 means the catalog declares no window (cannot be judged).
type candidateWindow struct {
	entry  string
	window int
}

// ctxWindowFallbackConfig is the resolved B7 knob carried through the combo
// pass. A nil *ctxWindowFallbackConfig means the knob is off and the caller must
// never reroute.
type ctxWindowFallbackConfig struct {
	// estTokens is the request's cheap token estimate (chars/4), computed once.
	estTokens int
}

// reorderForContextWindow rotates models so the first candidate whose context
// window fits the estimated request size leads the ladder. cfg nil (knob off)
// returns models unchanged — the historical byte-identical path.
func (h *ChatHandler) reorderForContextWindow(cfg *ctxWindowFallbackConfig, models []string) []string {
	if cfg == nil || len(models) <= 1 {
		return models
	}
	cands := make([]candidateWindow, 0, len(models))
	for _, m := range models {
		prefix, modelID, ok := strings.Cut(m, "/")
		provider, model := "", modelID
		if ok {
			provider = resolveProviderAlias(prefix)
		}
		cands = append(cands, candidateWindow{entry: m, window: h.contextWindowFor(provider, model)})
	}
	idx, reroute := contextWindowFallback(cands, cfg.estTokens, true)
	if !reroute || idx <= 0 || idx >= len(models) {
		return models
	}
	log.Info("combo", "context-window fallback", "to", models[idx], "estTokens", cfg.estTokens)
	out := make([]string, 0, len(models))
	out = append(out, models[idx])
	out = append(out, models[:idx]...)
	out = append(out, models[idx+1:]...)
	return out
}

// contextWindowFor returns the declared context window of one candidate, or 0
// when the catalog does not declare one (which the fallback treats as "cannot
// judge").
func (h *ChatHandler) contextWindowFor(provider, model string) int {
	return adapterContextWindow(provider + "/" + model)
}

// contextWindowFallback picks the first combo candidate whose context window
// fits the request's estimated token count (B7). It returns the index of the
// candidate to try first and whether a reroute is warranted.
//
// Contract:
//   - Gate off -> never reroute; the historical combo order stands (the estimate
//     is a guess, and reordering without an operator opt-in is a behavior change).
//   - Gate on + the first fitting candidate is already first -> no reroute (the
//     cheap entry stays in front).
//   - Gate on + the first candidate overflows and a later one fits -> reroute to
//     the FIRST fitting candidate (the smallest window that fits, so the cheapest
//     sufficient model wins).
//   - A candidate whose catalog declares no window (window <= 0) cannot be judged
//     and is skipped in the fit search; if nothing fits, no reroute — the loop
//     falls through to the normal exhaustion path rather than forcing an unfit
//     candidate.
//
// cands preserves the combo's stored order; the returned index is into it.
func contextWindowFallback(cands []candidateWindow, estTokens int, enabled bool) (int, bool) {
	if !enabled || len(cands) == 0 {
		return 0, false
	}
	// First fitting candidate wins. Not the biggest window — the smallest window
	// that fits is the cheapest sufficient model.
	for i, c := range cands {
		if c.window <= 0 {
			continue // cannot judge an undeclared window
		}
		if estTokens <= c.window {
			if i == 0 {
				return 0, false // already first: no reroute
			}
			return i, true
		}
	}
	return 0, false
}
