// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"slices"
	"testing"
)

// TestCustomThinkingFormatLevels pins TH-3/TH-4: an operator-set thinking
// format decides the level set for a custom model, and the caps cache is
// invalidated when the choice changes (a stale cache would keep serving the
// old set).
func TestCustomThinkingFormatLevels(t *testing.T) {
	t.Cleanup(func() { SetCustomModelThinkingFormat("acme", "m1", ""); ClearCustomModelCaps() })

	// A reasoning-capable custom model (the real flow publishes reasoning from
	// the Add Custom Model dialog). The format then decides the level set.
	SetCustomModelCaps("acme", "m1", Capabilities{Reasoning: true})
	SetCustomModelThinkingFormat("acme", "m1", "openai")
	levels := GetThinkingLevels("acme", "m1")
	for _, want := range []string{"none", "minimal", "low", "medium", "high", "xhigh"} {
		if !slices.Contains(levels, want) {
			t.Errorf("openai format: levels %v missing %q", levels, want)
		}
	}

	// Changing the format must be visible immediately (cache invalidated).
	SetCustomModelThinkingFormat("acme", "m1", "none")
	if got := GetThinkingLevels("acme", "m1"); got != nil {
		t.Errorf("none format: levels = %v, want nil", got)
	}

	// Auto clears back to the name-derived default.
	SetCustomModelThinkingFormat("acme", "m1", "openai")
	_ = GetThinkingLevels("acme", "m1")
	SetCustomModelThinkingFormat("acme", "m1", "")
	if got := customThinkingFormat("acme", "m1"); got != "" {
		t.Errorf("auto: customThinkingFormat = %q, want empty", got)
	}
}
