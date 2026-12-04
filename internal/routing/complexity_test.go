// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package routing

import "testing"

// longCodePrompt is a clearly-heavy prompt body: large, technical, code-shaped.
const longCodePrompt = "Refactor the authentication middleware to support multi-tenant " +
	"token validation with per-tenant rate limiting, caching, and structured error " +
	"propagation. Consider the following function signatures and edge cases ..."

func sameOrder(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestComplexityOrder_LightPromptPrefersCheap pins the headline: a light prompt
// (short text, no image, no tools) floats the CHEAP entry to the front so the
// expensive one is only a fallback.
func TestComplexityOrder_LightPromptPrefersCheap(t *testing.T) {
	light := `{"model":"m","messages":[{"role":"user","content":"hi"}]}`
	got := ComplexityOrder([]byte(light), []ComplexityCandidate{
		{Model: "expensive", CostPer1M: 15, HeavyOK: true},
		{Model: "cheap", CostPer1M: 0.5, HeavyOK: false},
	})
	if want := []string{"cheap", "expensive"}; !sameOrder(got, want) {
		t.Fatalf("light prompt order = %v, want %v", got, want)
	}
}

// TestComplexityOrder_HeavyPromptPrefersCapable pins the inverse: a heavy prompt
// (large + code + tools) floats the CAPABLE entry first even when it is the
// expensive one — a cheap text-only model would fail the turn.
func TestComplexityOrder_HeavyPromptPrefersCapable(t *testing.T) {
	heavy := `{"model":"m","messages":[{"role":"user","content":"` +
		longCodePrompt + `"}],"tools":[{"type":"function","function":{"name":"read"}}]}`
	got := ComplexityOrder([]byte(heavy), []ComplexityCandidate{
		{Model: "expensive", CostPer1M: 15, HeavyOK: true},
		{Model: "cheap", CostPer1M: 0.5, HeavyOK: false},
	})
	if want := []string{"expensive", "cheap"}; !sameOrder(got, want) {
		t.Fatalf("heavy prompt order = %v, want %v", got, want)
	}
}

// TestComplexityOrder_ImageIsHeavy pins that an image-bearing prompt routes to
// the capable entry even when it is short in characters.
func TestComplexityOrder_ImageIsHeavy(t *testing.T) {
	image := `{"model":"m","messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"data:image/png;base64,AAAA"}}]}]}`
	got := ComplexityOrder([]byte(image), []ComplexityCandidate{
		{Model: "expensive", CostPer1M: 15, HeavyOK: true},
		{Model: "cheap", CostPer1M: 0.5, HeavyOK: false},
	})
	if want := []string{"expensive", "cheap"}; !sameOrder(got, want) {
		t.Fatalf("image prompt order = %v, want %v", got, want)
	}
}

// TestComplexityOrder_SingleCandidateIsNoop covers the cheap path: one member
// has nothing to reorder.
func TestComplexityOrder_SingleCandidateIsNoop(t *testing.T) {
	light := `{"model":"m","messages":[{"role":"user","content":"hi"}]}`
	got := ComplexityOrder([]byte(light), []ComplexityCandidate{
		{Model: "only", CostPer1M: 1, HeavyOK: true},
	})
	if want := []string{"only"}; !sameOrder(got, want) {
		t.Fatalf("single candidate = %v, want [only]", got)
	}
}

// TestComplexityOrder_TieKeepsStoredOrder pins that equal-complexity candidates
// keep the operator's stored order (stable sort) — the strategy must not
// silently reorder when it has no signal.
func TestComplexityOrder_TieKeepsStoredOrder(t *testing.T) {
	light := `{"model":"m","messages":[{"role":"user","content":"hi"}]}`
	got := ComplexityOrder([]byte(light), []ComplexityCandidate{
		{Model: "first", CostPer1M: 1, HeavyOK: true},
		{Model: "second", CostPer1M: 1, HeavyOK: false},
	})
	if want := []string{"first", "second"}; !sameOrder(got, want) {
		t.Fatalf("tie order = %v, want stored order %v", got, want)
	}
}
