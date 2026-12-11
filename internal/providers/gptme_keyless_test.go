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

// TestGptmeCatalogEntry pins the catalog side of the xrouter port: the two
// served models are listed (the executor could answer them while /v1/models
// and the dashboard knew nothing) and the aliases xrouter publishes resolve.
func TestGptmeCatalogEntry(t *testing.T) {
	got := map[string]bool{}
	for _, m := range ProviderModels["gptme"] {
		got[m] = true
	}
	for _, want := range []string{"gpt-6-luna", "gpt-6-1-terra"} {
		if !got[want] {
			t.Errorf("ProviderModels[gptme] is missing %q: %v", want, ProviderModels["gptme"])
		}
	}
	for _, alias := range []string{"gm", "gpt-me", "gptme-web", "gpt6-me"} {
		if ResolveAlias(alias) != "gptme" {
			t.Errorf("alias %q resolves to %q, want gptme", alias, ResolveAlias(alias))
		}
	}
}

// TestNousCapabilitiesCoverRegistry pins the safe direction of the two lists:
// every seeded model has a capability row. The reverse is not asserted on
// purpose - nous is passthrough and its live fetcher can serve ids beyond the
// seed, for which a capability hint is still useful.
func TestNousCapabilitiesCoverRegistry(t *testing.T) {
	for _, m := range ProviderModels["nous"] {
		if _, ok := providerCapabilities["nous"][m]; !ok {
			t.Errorf("registry model %q has no capability row", m)
		}
	}
}

// TestReferenceMetadataParity pins the metadata the original 9router registry
// declares for two api-key providers: priority 120 and model passthrough.
func TestReferenceMetadataParity(t *testing.T) {
	for _, id := range []string{"dahl", "tokenharbor"} {
		meta := ProviderRegistry[id]
		if meta.Priority != 120 {
			t.Errorf("%s priority = %d, want 120 (9router registry)", id, meta.Priority)
		}
		if !meta.PassthroughModels {
			t.Errorf("%s PassthroughModels = false, want true (9router registry)", id)
		}
	}
}
