// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package translator

import (
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/reversiblerecall"
)

// bigTurn builds one oversized user turn whose content is `chars` characters.
func bigTurn(chars int) string {
	return strings.Repeat("z", chars)
}

// reversibleWindow returns squeeze options with a small window that forces a
// Pass-1 shortening of a long turn, in reversible mode.
func reversibleOpts(store *reversiblerecall.Store) SqueezeOptions {
	return SqueezeOptions{
		ContextWindow: 500,
		FillRatio:     0.5,
		MinTurns:      1,
		Reversible:    true,
		Store:         store,
	}
}

// permanentOpts is the same squeeze but in the historical (permanent) mode.
func permanentOpts() SqueezeOptions {
	return SqueezeOptions{
		ContextWindow: 500,
		FillRatio:     0.5,
		MinTurns:      1,
	}
}

// TestSqueeze_Reversible_ParksAndMarkers pins the headline: in reversible mode
// an oversized turn is replaced by a marker that carries a [9rx-ref:id] token and
// a get_original_context pointer, and the FULL original is recoverable.
func TestSqueeze_Reversible_ParksAndMarkers(t *testing.T) {
	store := reversiblerecall.NewStore(time.Hour)
	original := bigTurn(6000)
	msgs := []OpenAIMessage{{Role: "user", Content: original}}

	res := SqueezeContext(msgs, reversibleOpts(store))
	if !res.Changed {
		t.Fatal("reversible squeeze reported no change for an oversized turn")
	}
	// Find the shortened user turn.
	var found string
	for _, m := range res.Messages {
		if s, ok := m.Content.(string); ok && strings.Contains(s, reversiblerecall.MarkerPrefix) {
			found = s
		}
	}
	if found == "" {
		t.Fatalf("no [9rx-ref:id] marker in squeezed output: %+v", res.Messages)
	}
	if !strings.Contains(found, "get_original_context") {
		t.Errorf("marker does not point at get_original_context: %q", found)
	}
	// Extract the id and prove the original is recoverable verbatim.
	start := strings.Index(found, reversiblerecall.MarkerPrefix) + len(reversiblerecall.MarkerPrefix)
	end := strings.Index(found[start:], "]")
	id := found[start : start+end]
	got, ok := store.Recall(id)
	if !ok {
		t.Fatalf("stored payload not recoverable under id %q", id)
	}
	if got != original {
		t.Fatalf("recalled %d chars, want the original %d chars intact", len(got), len(original))
	}
}

// TestSqueeze_Permanent_LosesContent pins that the historical (non-reversible)
// path still permanently elides the middle — the OFF byte-identical contract.
func TestSqueeze_Permanent_LosesContent(t *testing.T) {
	original := bigTurn(6000)
	msgs := []OpenAIMessage{{Role: "user", Content: original}}

	res := SqueezeContext(msgs, permanentOpts())
	if !res.Changed {
		t.Fatal("permanent squeeze reported no change for an oversized turn")
	}
	for _, m := range res.Messages {
		if s, ok := m.Content.(string); ok && strings.Contains(s, reversiblerecall.MarkerPrefix) {
			t.Fatal("permanent mode emitted a reversible marker; OFF must stay byte-identical")
		}
	}
}

// TestSqueeze_Reversible_FitsIsNoop pins that a conversation which already fits
// is untouched in either mode (no marker, no store write).
func TestSqueeze_Reversible_FitsIsNoop(t *testing.T) {
	store := reversiblerecall.NewStore(time.Hour)
	msgs := []OpenAIMessage{{Role: "user", Content: "short"}}

	res := SqueezeContext(msgs, reversibleOpts(store))
	if res.Changed {
		t.Fatalf("fits: reversible squeeze changed a fitting conversation: %+v", res.Stats)
	}
	if s, _ := res.Messages[0].Content.(string); strings.Contains(s, reversiblerecall.MarkerPrefix) {
		t.Fatalf("fits: reversible squeeze emitted a marker: %q", s)
	}
}
