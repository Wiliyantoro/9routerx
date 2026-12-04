// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package routing

import (
	"encoding/json"
	"sort"
	"strings"
)

// longPromptChars is the body-character threshold past which a text prompt is
// treated as heavy. Below it a text-only turn is light and the strategy floats
// the cheap entry to the front.
const longPromptChars = 2000

// ComplexityCandidate is one combo member's cost/capability metadata the
// complexity strategy ranks on. CostPer1M is the model's price per million
// tokens; HeavyOK reports whether the entry can serve a heavy turn (vision,
// large context, tool orchestration). A cheap text-only model is HeavyOK=false.
type ComplexityCandidate struct {
	Model     string
	CostPer1M float64
	HeavyOK   bool
}

// promptComplexity reads the prompt body and reports whether the turn is heavy:
// it carries an image, carries tools, or is a long technical prompt. A heavy
// turn needs a capable model; a light one is cheap-model territory.
type promptComplexity struct {
	heavy    bool
	hasImage bool
	hasTools bool
	long     bool
}

func classifyPromptComplexity(body []byte) promptComplexity {
	var req struct {
		Messages []struct {
			Content any `json:"content"`
		} `json:"messages"`
		Tools []any `json:"tools"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return promptComplexity{}
	}

	totalChars := 0
	hasImage := false
	hasCodeFence := false
	for _, m := range req.Messages {
		switch c := m.Content.(type) {
		case string:
			totalChars += len(c)
			if strings.Contains(c, "```") {
				hasCodeFence = true
			}
		case []any:
			for _, block := range c {
				bm, ok := block.(map[string]any)
				if !ok {
					continue
				}
				if t, _ := bm["type"].(string); t == "image_url" || t == "image" {
					hasImage = true
				}
				if txt, _ := bm["text"].(string); txt != "" {
					totalChars += len(txt)
					if strings.Contains(txt, "```") {
						hasCodeFence = true
					}
				}
			}
		}
	}
	long := totalChars >= longPromptChars
	heavy := hasImage || len(req.Tools) > 0 || long || hasCodeFence
	return promptComplexity{heavy: heavy, hasImage: hasImage, hasTools: len(req.Tools) > 0, long: long}
}

// ComplexityOrder orders the combo candidates for a prompt by the B6 complexity
// strategy: a light turn floats the CHEAP capable entry to the front (a cheap
// model serves it fine, saving cost); a heavy turn floats a CAPABLE entry first
// because a cheap text-only model would fail it.
//
// Rank rule per candidate, given the prompt's heaviness:
//   - light turn: cheap first (ascending cost), capable and incapable equal.
//   - heavy turn: capable first, then cheap ascending — an incapable entry can
//     still serve as a last-resort fallback.
//
// Ties keep the operator's stored order (stable sort), so the strategy never
// silently reorders when it has no signal. The single-candidate case is a no-op.
func ComplexityOrder(body []byte, candidates []ComplexityCandidate) []string {
	if len(candidates) <= 1 {
		out := make([]string, len(candidates))
		for i, c := range candidates {
			out[i] = c.Model
		}
		return out
	}

	pc := classifyPromptComplexity(body)

	ranked := make([]ComplexityCandidate, len(candidates))
	copy(ranked, candidates)
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if pc.heavy {
			// Heavy: a capable entry outranks an incapable one; among equals,
			// cheap first.
			if a.HeavyOK != b.HeavyOK {
				return a.HeavyOK
			}
			return a.CostPer1M < b.CostPer1M
		}
		// Light: cheap first. Capability is irrelevant — a light turn is
		// servable by a cheap text-only model, which is the point.
		return a.CostPer1M < b.CostPer1M
	})

	out := make([]string, len(ranked))
	for i, c := range ranked {
		out[i] = c.Model
	}
	return out
}
