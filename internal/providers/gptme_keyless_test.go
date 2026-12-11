// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

// TestGptmeKeylessMetadata pins the owner-reported bug: the provider page said
// "keyless" while every form and endpoint asked for an API key. The gates read
// NoAuth (ProviderMeta.NoAuth for the catalog/UI, KnownProviders[id].NoAuth for
// the validate endpoint and the chat dispatcher), never AuthType.
func TestGptmeKeylessMetadata(t *testing.T) {
	meta, ok := ProviderRegistry["gptme"]
	if !ok {
		t.Fatal("gptme missing from the provider registry")
	}
	if !meta.NoAuth {
		t.Error("ProviderMeta.NoAuth must be true: the catalog and the UI read it, not AuthType")
	}
	cfg, ok := KnownProviders["gptme"]
	if !ok {
		t.Fatal("gptme missing from KnownProviders")
	}
	if !cfg.NoAuth {
		t.Error("KnownProviders[gptme].NoAuth must be true, or validate and dispatch still demand a key")
	}
}
