package providers_test

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// TestAntigravityCatalogIncludesGemini4Families keeps the combo model picker in
// sync with the models Antigravity serves. A served family missing from the
// catalog cannot be picked in a combo even though a request for it succeeds.
func TestAntigravityCatalogIncludesGemini4Families(t *testing.T) {
	have := make(map[string]bool, len(providers.ProviderModels["antigravity"]))
	for _, model := range providers.ProviderModels["antigravity"] {
		have[model] = true
	}
	for _, want := range []string{
		"gemini-4-hydrogen", "gemini-4-hydrogen-high", "gemini-4-hydrogen-xhigh",
		"gemini-4-carbon", "gemini-4-neon", "gemini-4-neon-xhigh",
		"gemini-helium", "gemini-helium-high", "gemini-helium-xhigh",
	} {
		if !have[want] {
			t.Errorf("antigravity catalog is missing %q", want)
		}
	}
}
