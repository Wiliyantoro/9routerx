// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

// TestOpencodeCatalogIncludesMuseEmber pins the model the newer Go port
// publishes for the free lane; it was answerable upstream but absent from our
// catalog, and its window is the per-model one the lane truncates to.
func TestOpencodeCatalogIncludesMuseEmber(t *testing.T) {
	found := false
	for _, m := range ProviderModels["opencode"] {
		if m == "muse-ember-1.1-free" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ProviderModels[opencode] is missing muse-ember-1.1-free: %v", ProviderModels["opencode"])
	}
	caps, ok := providerCapabilities["opencode"]["muse-ember-1.1-free"]
	if !ok {
		t.Fatal("no capability row for muse-ember-1.1-free")
	}
	if caps.ContextWindow != 1048576 || caps.MaxOutput != 270000 {
		t.Errorf("caps = %d/%d, want 1048576/270000", caps.ContextWindow, caps.MaxOutput)
	}
}
